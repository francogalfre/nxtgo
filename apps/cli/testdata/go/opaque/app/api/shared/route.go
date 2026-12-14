package route

import (
	"net/http"

	"example.com/opaque/internal/web"
)

func GET(w http.ResponseWriter, r *http.Request) {
	web.Report(w)
}
