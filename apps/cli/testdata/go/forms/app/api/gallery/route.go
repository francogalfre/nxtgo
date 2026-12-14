package route

import (
	"encoding/json"
	"net/http"
)

func POST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	total := len(r.MultipartForm.File["photos"]) + len(r.PostForm["tag"]) + len(r.MultipartForm.Value["caption"])

	json.NewEncoder(w).Encode(total)
}
