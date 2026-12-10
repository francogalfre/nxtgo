package route

import (
	"fmt"
	"net/http"
)

const maxUpload = 10 << 20

func POST(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload)

	if err := r.ParseMultipartForm(maxUpload); err != nil {
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fmt.Fprintf(w, "%s: %s (%d bytes)", r.FormValue("name"), header.Filename, header.Size)
}
