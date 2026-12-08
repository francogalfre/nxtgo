package route

import (
	"encoding/json"
	"net/http"
)

type draft struct {
	Text string `json:"text"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(draft{Text: "private folders are not routes"})
}
