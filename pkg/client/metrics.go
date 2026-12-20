package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	clientTypes "github.com/inonius/v3cli/api/client"
	v3 "github.com/inonius/v3cli/api/v3"
)

// GetSessionMetrics waits for the packet loss and hop counts, which the server
// calculates within a few seconds after the session is finished.
// It returns nil if the server does not support them.
func (c *SpeedtestClient) GetSessionMetrics(ctx context.Context, interval, timeout time.Duration) (*v3.SessionMetrics, error) {
	return c.waitSessionMetrics(ctx, interval, timeout, func(m *v3.SessionMetrics) bool { return m.Status == "ready" })
}

// GetEarlyMetrics is for one IP version whose test is over, while the session is not finished yet.
func (c *SpeedtestClient) GetEarlyMetrics(ctx context.Context, isIPv4 bool, interval, timeout time.Duration) (*v3.SessionMetrics, error) {
	return c.waitSessionMetrics(ctx, interval, timeout, func(m *v3.SessionMetrics) bool {
		if isIPv4 {
			return m.ReadyIPv4
		}
		return m.ReadyIPv6
	})
}

func (c *SpeedtestClient) waitSessionMetrics(ctx context.Context, interval, timeout time.Duration, ready func(*v3.SessionMetrics) bool) (*v3.SessionMetrics, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	u := strings.TrimRight(c.v3Client.Config.Endpoint, "/") + "/session/metrics?uuid=" + url.QueryEscape(c.v3Client.Result.Session.UUID)
	lastErr := fmt.Errorf("not ready")
	for {
		m, status, err := c.fetchSessionMetrics(ctx, u)
		switch {
		case err != nil:
			lastErr = err
		case status == http.StatusNotFound:
			return nil, nil
		case status != http.StatusOK:
			lastErr = fmt.Errorf("server returned status %d", status)
		case ready(m):
			return m, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("timed out: %w", lastErr)
		case <-time.After(interval):
		}
	}
}

func (c *SpeedtestClient) fetchSessionMetrics(ctx context.Context, u string) (*v3.SessionMetrics, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", UserAgent())
	resp, err := c.v3Client.HttpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, nil
	}
	m := &v3.SessionMetrics{}
	if err := json.NewDecoder(resp.Body).Decode(m); err != nil {
		return nil, 0, err
	}
	return m, resp.StatusCode, nil
}

// metricsOf picks the values of one IP version. All are nil if not available.
func metricsOf(m *v3.SessionMetrics, isIPv4 bool) clientTypes.PacketLoss {
	switch {
	case m == nil:
		return clientTypes.PacketLoss{}
	case isIPv4:
		return clientTypes.PacketLoss{Download: m.RetransmitRateDLIPv4, Upload: m.RetransmitRateULIPv4, Hops: m.HopCountIPv4}
	default:
		return clientTypes.PacketLoss{Download: m.RetransmitRateDLIPv6, Upload: m.RetransmitRateULIPv6, Hops: m.HopCountIPv6}
	}
}

// metricsLine is the text for the log, e.g. "IPv4 Packet Loss Download 0.31% Upload 0.61% / Hops 9"
func metricsLine(m *v3.SessionMetrics, isIPv4 bool) string {
	l := metricsOf(m, isIPv4)
	return fmt.Sprintf("%s Packet Loss Download %s%% Upload %s%% / Hops %s", ipName(isIPv4), formatLoss(l.Download), formatLoss(l.Upload), formatHops(l.Hops))
}

func ipName(isIPv4 bool) string {
	if isIPv4 {
		return "IPv4"
	}
	return "IPv6"
}

func formatLoss(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.2f", *v)
}

func formatHops(v *int32) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprint(*v)
}

// quietMetrics is the part of the --quiet output, e.g.
// "IPv4PacketLossUpload 0.61 % IPv4PacketLossDownload 0.31 % IPv4Hops 9"
func quietMetrics(name string, m clientTypes.PacketLoss) string {
	return fmt.Sprintf("%sPacketLossUpload %s %% %sPacketLossDownload %s %% %sHops %s",
		name, formatLoss(m.Upload), name, formatLoss(m.Download), name, formatHops(m.Hops))
}
