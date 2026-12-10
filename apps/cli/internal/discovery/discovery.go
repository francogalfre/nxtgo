// Package discovery holds the types every discovery step shares.
package discovery

type ParamKind int

const (
	// ParamSingle is [id], which becomes a string.
	ParamSingle ParamKind = iota
	// ParamCatchAll is [...slug], which becomes string[].
	ParamCatchAll
	// ParamOptionalCatchAll is [[...slug]], which becomes string[] | undefined.
	ParamOptionalCatchAll
)

type Param struct {
	Name string
	Kind ParamKind
}

type Warning struct {
	Directory string
	Message   string
}

type Route struct {
	Directory string
	// OutputPath is relative to the output root, with (group) segments dropped.
	OutputPath string
	Params     []Param
	GoFiles    []string
}
