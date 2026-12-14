package routes

import (
	"reflect"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

type formCase struct {
	method string
	source string
	form   *analyzer.Form
	query  []string
}

func urlencoded(names ...string) *analyzer.Form {
	form := &analyzer.Form{}
	for _, name := range names {
		form.Fields = append(form.Fields, analyzer.FormField{Name: name})
	}

	return form
}

func multipartForm(fields ...analyzer.FormField) *analyzer.Form {
	return &analyzer.Form{Fields: fields, Multipart: true}
}

var formCases = map[string]formCase{
	"form value":      {"POST", `_ = r.FormValue("name")`, urlencoded("name"), nil},
	"post form value": {"PUT", `_ = r.PostFormValue("name")`, urlencoded("name"), nil},
	"form get": {"PATCH", `_ = r.Form.Get("b")
	_ = r.PostForm.Get("a")`, urlencoded("a", "b"), nil},
	"index and variable": {"POST", `values := r.PostForm
	_ = values.Get("a")
	_ = r.Form["b"]`, &analyzer.Form{Fields: []analyzer.FormField{{Name: "a"}, {Name: "b", Repeated: true}}}, nil},
	"url query stays query": {"POST", `_ = r.URL.Query().Get("page")
	_ = r.FormValue("name")`, urlencoded("name"), []string{"page"}},
	"file": {"POST", `_, _, _ = r.FormFile("file")
	_ = r.FormValue("name")`, multipartForm(analyzer.FormField{Name: "file", File: true}, analyzer.FormField{Name: "name"}), nil},
	"parse multipart": {"POST", `_ = r.ParseMultipartForm(1024)
	_ = r.FormValue("name")`, multipartForm(analyzer.FormField{Name: "name"}), nil},
	"multipart maps": {"POST", `_ = r.ParseMultipartForm(1024)
	_ = r.MultipartForm.Value["name"]
	_ = r.MultipartForm.File["photos"]`, multipartForm(analyzer.FormField{Name: "name", Repeated: true},
		analyzer.FormField{Name: "photos", File: true, Repeated: true}), nil},
	"limited body": {"POST", `r.Body = http.MaxBytesReader(w, r.Body, 1024)
	_ = r.ParseForm()
	_ = r.FormValue("name")`, urlencoded("name"), nil},
	"limited multipart body": {"POST", `r.Body = http.MaxBytesReader(w, r.Body, 1024)
	_ = r.ParseMultipartForm(1024)`, multipartForm(), nil},
	"parse form alone": {"POST", `_ = r.ParseForm()`, nil, nil},
	"get keeps form value as query": {"GET", `_ = r.ParseForm()
	_ = r.FormValue("name")
	_ = r.Form.Get("page")`, nil, []string{"name", "page"}},
	"delete keeps form value as query": {"DELETE", `_ = r.FormValue("name")`, nil, []string{"name"}},
}

func TestForms(t *testing.T) {
	for name, test := range formCases {
		t.Run(name, func(t *testing.T) {
			route := analyzeHandler(t, "func "+test.method+"(w http.ResponseWriter, r *http.Request) {\n\t"+test.source+"\n}")
			method := route.Methods[0]

			if !reflect.DeepEqual(method.Form, test.form) {
				t.Errorf("form: got %+v, want %+v", method.Form, test.form)
			}

			if !reflect.DeepEqual(method.Query, test.query) && (len(method.Query) != 0 || len(test.query) != 0) {
				t.Errorf("query: got %v, want %v", method.Query, test.query)
			}

			if len(route.Warnings) != 0 {
				t.Errorf("got warnings %+v, want none", route.Warnings)
			}
		})
	}
}

func TestFormReadsThatCannotBeFollowedWarn(t *testing.T) {
	tests := map[string]string{
		"dynamic key":  `_ = r.FormValue(r.URL.Path)`,
		"dynamic file": `_, _, _ = r.FormFile(r.URL.Path)`,
		"range":        `for key := range r.PostForm { _ = key }`,
		"all files":    `_ = len(r.MultipartForm.File)`,
	}

	for name, source := range tests {
		t.Run(name, func(t *testing.T) {
			assertWarned(t, analyzeHandler(t, "func POST(w http.ResponseWriter, r *http.Request) {\n\t"+source+"\n}"), "form fields")
		})
	}
}

func TestReadBodyNextToAFormStillWarns(t *testing.T) {
	route := analyzeHandler(t, `func POST(w http.ResponseWriter, r *http.Request) {
	_, _ = io.ReadAll(r.Body)
	_ = r.FormValue("name")
}`)

	assertWarned(t, route, "request body is read")
}
