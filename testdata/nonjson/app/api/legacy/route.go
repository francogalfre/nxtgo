package route

import "net/http"

func GET(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/api/health", http.StatusMovedPermanently)
}
