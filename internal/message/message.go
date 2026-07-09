package message

// shared structs eg voteMessage, resultMessage
type Message struct {
	Type    string         `json:"type"`
	Option  string         `json:"option"`
	Tallies map[string]int `json:"tallies"`
}
