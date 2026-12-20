package client

import (
	"net/url"
	"strings"

	clientTypes "github.com/inonius/v3cli/api/client"
)

// resultURL returns the URL of the result image, or "" if the result was not saved.
func resultURL(resultsURL string, r *clientTypes.SpeedtestResult) string {
	if r == nil || r.ID == nil || *r.ID == "" {
		return ""
	}
	if resultsURL == "" {
		resultsURL = strings.TrimRight(r.Server.URL, "/") + "/results/"
	}
	return resultsURL + "?id=" + url.QueryEscape(*r.ID)
}

// resultURLLines is the text for the log. With packet loss support, the image of
// either result shows both IP versions, so that one URL is enough.
func resultURLLines(r *clientTypes.Result, resultsURL string) []string {
	v4 := resultURL(resultsURL, r.SpeedtestResultPair.IPv4Result)
	v6 := resultURL(resultsURL, r.SpeedtestResultPair.IPv6Result)
	if r.Metrics != nil && v4 != "" && v6 != "" {
		// same as the web: the one tested later
		if r.Session.PreferIPv6 {
			return []string{"Result " + v4}
		}
		return []string{"Result " + v6}
	}
	var lines []string
	if v4 != "" {
		lines = append(lines, "IPv4 Result "+v4)
	}
	if v6 != "" {
		lines = append(lines, "IPv6 Result "+v6)
	}
	return lines
}
