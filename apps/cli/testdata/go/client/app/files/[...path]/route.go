package route

import (
	"fmt"
	"net/http"
	"strings"
)

func GET(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, strings.Join(ParamValues(r, "path"), "/"))
}
