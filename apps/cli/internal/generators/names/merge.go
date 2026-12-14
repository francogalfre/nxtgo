package names

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// classes groups the declarations with the same name and the same definition, following references.
// It starts by assuming equal names are equal types and splits them until nothing changes, so recursive types merge too.
func classes(declarations []semantics.Declaration) map[semantics.Key]int {
	current := map[semantics.Key]int{}
	byName := map[string]int{}

	for _, declaration := range declarations {
		name := capitalize(declaration.Name)
		if _, known := byName[name]; !known {
			byName[name] = len(byName)
		}

		current[declaration.Key()] = byName[name]
	}

	count := len(byName)

	for {
		next, total := refine(declarations, current)
		if total == count {
			return next
		}

		current, count = next, total
	}
}

func refine(declarations []semantics.Declaration, current map[semantics.Key]int) (map[semantics.Key]int, int) {
	next := map[semantics.Key]int{}
	bySignature := map[string]int{}

	for _, declaration := range declarations {
		signature := strconv.Itoa(current[declaration.Key()]) + definition(declaration, current)
		if _, known := bySignature[signature]; !known {
			bySignature[signature] = len(bySignature)
		}

		next[declaration.Key()] = bySignature[signature]
	}

	return next, len(bySignature)
}

// definition writes everything that shapes the output of a declaration, naming references by their class.
func definition(declaration semantics.Declaration, class map[semantics.Key]int) string {
	var out strings.Builder

	fmt.Fprintf(&out, "%q %t ", declaration.Params, declaration.IsStruct)
	describe(&out, semantics.Type{Kind: semantics.KindObject, Fields: declaration.Fields}, class)
	describe(&out, declaration.Alias, class)

	return out.String()
}

func describe(out *strings.Builder, current semantics.Type, class map[semantics.Key]int) {
	if current.Kind == semantics.KindRef {
		fmt.Fprintf(out, "ref%d", class[semantics.Key{Package: current.Package, Name: current.Name}])
	} else {
		fmt.Fprintf(out, "%d%q", current.Kind, current.Name)
	}

	out.WriteString("(")

	for _, item := range current.Items {
		describe(out, item, class)
	}

	for _, field := range current.Fields {
		fmt.Fprintf(out, "%q %t %q:", field.Name, field.Optional, field.Validate)

		if field.Validate != "" {
			fmt.Fprintf(out, "%d %t ", field.Scalar, field.Nilable)
		}

		describe(out, field.Type, class)
	}

	out.WriteString(")")
}
