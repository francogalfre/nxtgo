// Package web holds helpers two routes share.
package web

import (
	"encoding/json"
	"net/http"
)

func JSON(w http.ResponseWriter, v any) {
	json.NewEncoder(w).Encode(v)
}

func load() any {
	return nil
}

func Report(w http.ResponseWriter) {
	JSON(w, load())
}
