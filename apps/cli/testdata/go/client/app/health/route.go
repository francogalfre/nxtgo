package route

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Health struct {
	OK bool `json:"ok"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("plain") != "" {
		fmt.Fprint(w, "ok")
		return
	}

	json.NewEncoder(w).Encode(Health{OK: true})
}

func HEAD(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
