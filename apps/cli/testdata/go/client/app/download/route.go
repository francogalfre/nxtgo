package route

import "net/http"

func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Write([]byte{1, 2, 3})
}
