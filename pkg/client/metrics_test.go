package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	clientTypes "github.com/inonius/v3cli/api/client"
	v3 "github.com/inonius/v3cli/api/v3"
)

func metricsClient(url string) *SpeedtestClient {
	return &SpeedtestClient{v3Client: &clientTypes.Client{
		HttpClient: http.DefaultClient,
		Config:     &clientTypes.Config{Endpoint: url},
		Result:     &clientTypes.Result{Session: v3.SpeedtestSession{UUID: "u-1"}},
	}}
}

func TestGetSessionMetrics(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/session/metrics" || r.URL.Query().Get("uuid") != "u-1" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		switch calls {
		case 1:
			w.WriteHeader(http.StatusInternalServerError)
		case 2:
			fmt.Fprint(w, `{"status":"pending","retransmitRateDLIPv4":9}`)
		default:
			fmt.Fprint(w, `{"status":"ready","retransmitRateDLIPv4":0,"retransmitRateULIPv4":0.614,"hopCountIPv4":9}`)
		}
	}))
	defer srv.Close()

	m, err := metricsClient(srv.URL).GetSessionMetrics(context.Background(), time.Millisecond, 5*time.Second)
	if err != nil || m == nil || calls != 3 {
		t.Fatalf("m=%v err=%v calls=%d", m, err, calls)
	}
	if got := quietMetrics("IPv4", metricsOf(m, true)); got != "IPv4PacketLossUpload 0.61 % IPv4PacketLossDownload 0.00 % IPv4Hops 9" {
		t.Error(got)
	}
	// 0% is a result, unlike a missing value
	b, _ := json.Marshal(clientTypes.SimplifiedSpeedtestResult{PacketLoss: metricsOf(m, true)})
	if !strings.Contains(string(b), `"packet_loss_download":0,`) {
		t.Error(string(b))
	}
	b, _ = json.Marshal(clientTypes.SimplifiedSpeedtestResult{PacketLoss: metricsOf(m, false)})
	if strings.Contains(string(b), "packet_loss") || strings.Contains(string(b), "hops") {
		t.Error(string(b))
	}
}

func TestGetSessionMetricsUnavailable(t *testing.T) {
	old := httptest.NewServer(http.NotFoundHandler())
	defer old.Close()
	if m, err := metricsClient(old.URL).GetSessionMetrics(context.Background(), time.Hour, 5*time.Second); m != nil || err != nil {
		t.Errorf("m=%v err=%v", m, err)
	}

	pending := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"pending","retransmitRateDLIPv4":9}`)
	}))
	defer pending.Close()
	if m, err := metricsClient(pending.URL).GetSessionMetrics(context.Background(), time.Millisecond, 100*time.Millisecond); m != nil || err == nil {
		t.Errorf("m=%v err=%v", m, err)
	}
}

func TestGetEarlyMetrics(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"pending","readyIPv6":true,"retransmitRateDLIPv6":0.25,"retransmitRateULIPv6":0,"hopCountIPv6":11}`)
	}))
	defer srv.Close()
	c := metricsClient(srv.URL)
	m, err := c.GetEarlyMetrics(context.Background(), false, time.Millisecond, 5*time.Second)
	if err != nil || m == nil {
		t.Fatalf("m=%v err=%v", m, err)
	}
	if got := metricsLine(m, false); got != "IPv6 Packet Loss Download 0.25% Upload 0.00% / Hops 11" {
		t.Error(got)
	}
	if m, err := c.GetEarlyMetrics(context.Background(), true, time.Millisecond, 50*time.Millisecond); m != nil || err == nil {
		t.Errorf("IPv4 is not ready: m=%v err=%v", m, err)
	}
}

func TestResultURL(t *testing.T) {
	result := func(server, id string) *clientTypes.SpeedtestResult {
		r := &clientTypes.SpeedtestResult{ID: &id}
		r.Server.URL = server
		return r
	}
	v4, v6 := result("https://v4.example.com", "A"), result("https://v6.example.com/", "B")
	pair := func(v4, v6 *clientTypes.SpeedtestResult) clientTypes.SpeedtestResultPair {
		return clientTypes.SpeedtestResultPair{IPv4Result: v4, IPv6Result: v6}
	}
	m := &v3.SessionMetrics{}
	prefer := v3.SpeedtestSession{PreferIPv6: true}
	for name, c := range map[string]struct {
		r    clientTypes.Result
		base string
		want string
	}{
		"old server": {clientTypes.Result{SpeedtestResultPair: pair(v4, v6)}, "", "IPv4 Result https://v4.example.com/results/?id=A|IPv6 Result https://v6.example.com/results/?id=B"},
		"combined":   {clientTypes.Result{SpeedtestResultPair: pair(v4, v6), Metrics: m}, "https://d.example.com/results/", "Result https://d.example.com/results/?id=B"},
		"IPv6 first": {clientTypes.Result{SpeedtestResultPair: pair(v4, v6), Metrics: m, Session: prefer}, "", "Result https://v4.example.com/results/?id=A"},
		"IPv4 only":  {clientTypes.Result{SpeedtestResultPair: pair(v4, nil), Metrics: m}, "", "IPv4 Result https://v4.example.com/results/?id=A"},
		"not saved":  {clientTypes.Result{SpeedtestResultPair: pair(result("https://v4.example.com", ""), nil)}, "", ""},
		"all failed": {clientTypes.Result{}, "", ""},
	} {
		if got := strings.Join(resultURLLines(&c.r, c.base), "|"); got != c.want {
			t.Errorf("%s: %q", name, got)
		}
	}
}
