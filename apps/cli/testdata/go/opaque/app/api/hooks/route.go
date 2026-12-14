package route

import (
	"io"
	"net/http"
)

func POST(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(r.Body)
	if err != nil || len(payload) == 0 {
		http.Error(w, "empty", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
