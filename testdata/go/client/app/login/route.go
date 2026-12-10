package route

import (
	"fmt"
	"net/http"
)

func POST(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, r.FormValue("user"))
}
