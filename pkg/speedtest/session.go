package speedtest

import "net/http"

// sessionTransport adds the session uuid to every request of the speedtest,
// so that the server can record which connections the session used (packet loss).
type sessionTransport struct {
	base http.RoundTripper
	uuid string
}

func (t sessionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	q := req.URL.Query()
	q.Set("uuid", t.uuid)
	req.URL.RawQuery = q.Encode()
	return t.base.RoundTrip(req)
}

// telemetryExtra has the same shape as the one the web frontend sends.
// The server uses it to show the packet loss of the session in the result image.
type telemetryExtra struct {
	ServerName string                `json:"server"`
	Extra      telemetryExtraSession `json:"extra"`
}

type telemetryExtraSession struct {
	TypeName    string `json:"type_name"` // "ipv4" or "ipv6"
	SessionUUID string `json:"speedtest_session_uuid"`
}

func newTelemetryExtra(serverName, ipVersion, sessionUUID string) telemetryExtra {
	return telemetryExtra{serverName, telemetryExtraSession{ipVersion, sessionUUID}}
}
