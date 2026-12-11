package route

import (
	"encoding/json"
	"net/http"
)

type Profile struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func GET(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(Profile{Name: r.FormValue("name")})
}

func POST(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}

	profile := Profile{Name: r.PostForm.Get("name"), Email: r.PostFormValue("email")}

	if r.URL.Query().Get("preview") == "true" {
		profile.Email = ""
	}

	json.NewEncoder(w).Encode(profile)
}
