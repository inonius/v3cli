package speedtest

import (
	"encoding/json"
	"testing"
)

func TestTelemetryExtra(t *testing.T) {
	b, err := json.Marshal(newTelemetryExtra("server-a", "ipv6", "0193e0a1-1111-7222-8333-444455556666"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"server":"server-a","extra":{"type_name":"ipv6","speedtest_session_uuid":"0193e0a1-1111-7222-8333-444455556666"}}`
	if string(b) != want {
		t.Errorf("got %s", b)
	}
}
