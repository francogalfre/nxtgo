package route

import (
	"encoding/json"
	"net/http"
)

type Page struct {
	Slug []string `json:"slug"`
}

// GET forgets the Content-Type on purpose: the client still reads JSON.
func GET(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(Page{Slug: ParamValues(r, "slug")})
}
