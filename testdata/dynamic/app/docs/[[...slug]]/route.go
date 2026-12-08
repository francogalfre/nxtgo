package route

import (
	"encoding/json"
	"net/http"
	"strings"
)

type docPage struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	slug := strings.Join(ParamValues(r, "slug"), "/")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(docPage{Slug: slug, Title: "Docs"})
}
