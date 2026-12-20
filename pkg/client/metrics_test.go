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
