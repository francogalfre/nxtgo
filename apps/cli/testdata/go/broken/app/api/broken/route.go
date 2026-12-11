package route

import (
	"net/http"

	"example.com/nothere/missing"
)

func GET(w http.ResponseWriter, r *http.Request) {
	missing.Write(w)
}
