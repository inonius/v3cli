package v3

// SessionMetrics is the packet loss (%) and hop counts observed on the server
// side. null: not available
type SessionMetrics struct {
	Status               string   `json:"status"` // ready, pending
	RetransmitRateDLIPv4 *float64 `json:"retransmitRateDLIPv4"`
	RetransmitRateULIPv4 *float64 `json:"retransmitRateULIPv4"`
	RetransmitRateDLIPv6 *float64 `json:"retransmitRateDLIPv6"`
	RetransmitRateULIPv6 *float64 `json:"retransmitRateULIPv6"`
	HopCountIPv4         *int32   `json:"hopCountIPv4"`
	HopCountIPv6         *int32   `json:"hopCountIPv6"`
}
