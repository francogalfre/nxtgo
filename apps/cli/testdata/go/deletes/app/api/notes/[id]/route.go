package route

import "net/http"

func DELETE(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
