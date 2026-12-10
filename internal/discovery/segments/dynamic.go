package segments

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/discovery"
)

// dynamicForms are the bracket forms Next.js accepts, longest prefix first.
var dynamicForms = []struct {
	prefix string
	suffix string
	kind   discovery.ParamKind
}{
	{"[[...", "]]", discovery.ParamOptionalCatchAll},
	{"[...", "]", discovery.ParamCatchAll},
	{"[", "]", discovery.ParamSingle},
}

const paramNameChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-"

func isGroupSegment(segment string) bool {
	return strings.HasPrefix(segment, "(") && strings.HasSuffix(segment, ")")
}

func parseParam(segment string) (discovery.Param, bool) {
	for _, form := range dynamicForms {
		if strings.HasPrefix(segment, form.prefix) && strings.HasSuffix(segment, form.suffix) {
			name := segment[len(form.prefix) : len(segment)-len(form.suffix)]

			return discovery.Param{Name: name, Kind: form.kind}, isParamName(name)
		}
	}

	return discovery.Param{}, false
}

func isParamName(name string) bool {
	if name == "" {
		return false
	}

	for _, char := range name {
		if !strings.ContainsRune(paramNameChars, char) {
			return false
		}
	}

	return true
}
