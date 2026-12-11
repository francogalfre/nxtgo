package route

import (
	"encoding/json"
	"net/http"
)

type IssueResponse struct {
	ID     int      `json:"id"`
	Title  string   `json:"title"`
	Labels []string `json:"labels"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	issues := findIssues(state)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"issues":  issues,
		"count":   len(issues),
		"state":   state,
		"hasMore": false,
		"labels":  []string{},
	})
}

func findIssues(state string) []IssueResponse {
	return nil
}
