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
