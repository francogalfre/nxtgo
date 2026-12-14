package routes

import (
	"slices"
	"testing"
)

func TestWriteWithoutContentTypeIsUnknown(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Unknown:"}) {
		t.Fatalf("got %v, want Unknown", got)
	}

	assertWarned(t, route, "Content-Type")
}

func TestWriteWithBinaryContentTypeIsBinary(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Write([]byte("%PDF"))
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Binary:"}) {
		t.Fatalf("got %v, want Binary", got)
	}
}

func TestContentTypeThroughHeaderVariable(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("Content-Type", "text/plain")
	w.Write([]byte("hello"))
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Text:"}) {
		t.Fatalf("got %v, want Text", got)
	}
}

func TestContentTypeSetInBranchIsUnknownAfterwards(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/x" {
		w.Header().Set("Content-Type", "application/pdf")
	}
	w.Write([]byte("data"))
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Unknown:"}) {
		t.Fatalf("got %v, want Unknown", got)
	}

	assertWarned(t, route, "Content-Type")
}

func TestEncoderWritingElsewhereIsNotAResponse(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	var buffer bytes.Buffer
	json.NewEncoder(&buffer).Encode(map[string]int{"a": 1})
	w.Header().Set("Content-Type", "application/pdf")
	w.Write(buffer.Bytes())
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Binary:"}) {
		t.Fatalf("got %v, want only the Binary write", got)
	}
}

func TestEncoderOfUnknownWriterWarns(t *testing.T) {
	route := analyzeHandler(t, `func newEncoder(w http.ResponseWriter) *json.Encoder { return json.NewEncoder(w) }

func GET(w http.ResponseWriter, r *http.Request) {
	newEncoder(w).Encode(map[string]int{"a": 1})
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Unknown:"}) {
		t.Fatalf("got %v, want Unknown", got)
	}

	assertWarned(t, route, "encoder")
}

func TestWrappedWriterWarns(t *testing.T) {
	route := analyzeHandler(t, `type recorder struct {
	http.ResponseWriter
	status int
}

func GET(w http.ResponseWriter, r *http.Request) {
	wrapped := &recorder{ResponseWriter: w}
	json.NewEncoder(wrapped).Encode(map[string]int{"a": 1})
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Unknown:"}) {
		t.Fatalf("got %v, want Unknown", got)
	}

	assertWarned(t, route, "wrapped")
}

func TestUnfollowedCallWithWriterWarns(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	respond := func(w http.ResponseWriter) { json.NewEncoder(w).Encode(1) }
	respond(w)
}`)

	assertWarned(t, route, "respond")
}

func TestDeepHelperChainWarns(t *testing.T) {
	route := analyzeHandler(t, `func level3(w http.ResponseWriter) { json.NewEncoder(w).Encode(1) }
func level2(w http.ResponseWriter) { level3(w) }
func level1(w http.ResponseWriter) { level2(w) }

func GET(w http.ResponseWriter, r *http.Request) {
	level1(w)
}`)

	if got := responseTypes(route); !slices.Equal(got, []string{"Unknown:"}) {
		t.Fatalf("got %v, want Unknown", got)
	}

	assertWarned(t, route, "level3")
}

func TestUnfollowedCallWithRequestWarns(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	reader := func(r *http.Request) string { return r.URL.Path }
	_ = reader(r)
}`)

	assertWarned(t, route, "reader")
}

func TestDeferredWriteWarns(t *testing.T) {
	route := analyzeHandler(t, `func GET(w http.ResponseWriter, r *http.Request) {
	defer w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]int{"a": 1})
}`)

	assertWarned(t, route, "deferred")
}
