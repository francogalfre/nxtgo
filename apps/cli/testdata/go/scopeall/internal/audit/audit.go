package audit

type Entry struct {
	At     string `json:"at"`
	Action string `json:"action"`
}
