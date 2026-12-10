package route

import (
	"encoding/json"
	"net/http"

	"example.com/notes/internal/store"
)

func GET(w http.ResponseWriter, r *http.Request) {
	note, ok := store.Get(ParamValues(r, "id")[0])

	if !ok {
		http.Error(w, "note not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note)
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	store.Delete(r.PathValue("id"))
	w.WriteHeader(http.StatusNoContent)
}
