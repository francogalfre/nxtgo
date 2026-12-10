// Package client writes the typed fetch client that ends api.ts.
package client

import (
	_ "embed"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
)

//go:embed runtime.ts
var runtimeSource string

// runtime uses \n on every platform, even when git checks the file out with CRLF.
var runtime = strings.ReplaceAll(runtimeSource, "\r\n", "\n")

// Source is the two tables the client reads at run time, followed by the client itself.
func Source(endpoints []generators.Endpoint) []byte {
	var kinds, multipart []string

	for _, endpoint := range endpoints {
		if endpoint.Mode != generators.ModeJSON {
			kinds = append(kinds, "  "+zod.Quote(endpoint.Key())+": "+zod.Quote(string(endpoint.Mode))+",\n")
		}

		if endpoint.Multipart {
			multipart = append(multipart, "  "+zod.Quote(endpoint.Key())+",\n")
		}
	}

	var out strings.Builder

	out.WriteString("\ntype ResponseKind = \"text\" | \"blob\" | \"none\" | \"text|json\" | \"blob|json\";\n")
	out.WriteString("\n// How to read a successful response. Routes not listed here answer with JSON.\n")
	out.WriteString("const responseKinds: { [route: string]: ResponseKind | undefined } = " + block("{", kinds, "}") + ";\n")
	out.WriteString("\n// Routes that only accept multipart/form-data.\n")
	out.WriteString("const multipartRoutes: string[] = " + block("[", multipart, "]") + ";\n")
	out.WriteString("\n" + runtime)

	return []byte(out.String())
}

func block(opening string, lines []string, closing string) string {
	if len(lines) == 0 {
		return opening + closing
	}

	return opening + "\n" + strings.Join(lines, "") + closing
}
