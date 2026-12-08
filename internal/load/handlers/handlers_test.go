package handlers

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// checkRoute type-checks a route.go that imports nothing, which is enough to exercise the warnings.
func checkRoute(t *testing.T, source string) (*token.FileSet, []*ast.File, *types.Info) {
	t.Helper()

	fileSet := token.NewFileSet()

	file, err := parser.ParseFile(fileSet, "route.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
	config := &types.Config{Error: func(error) {}}

	if _, err := config.Check("route", fileSet, []*ast.File{file}, info); err != nil {
		t.Log(err)
	}

	return fileSet, []*ast.File{file}, info
}

func TestFindWarnsAboutWrongSignatures(t *testing.T) {
	fileSet, files, info := checkRoute(t, "package route\n\nfunc GET() {}\n")

	handlers, warnings, problems := Find(fileSet, files, info)

	if len(handlers) != 0 || len(problems) != 0 || len(warnings) != 1 {
		t.Fatalf("got %d handlers, %d warnings, %d problems", len(handlers), len(warnings), len(problems))
	}

	if !strings.Contains(warnings[0].Message, "GET is not a handler") {
		t.Errorf("warning = %q", warnings[0].Message)
	}
}

func TestFindWarnsAboutVariableHandlers(t *testing.T) {
	fileSet, files, info := checkRoute(t, "package route\n\nvar PUT = 1\n\nconst other = 2\n")

	_, warnings, _ := Find(fileSet, files, info)

	if len(warnings) != 1 || !strings.Contains(warnings[0].Message, "Next ignores handlers declared as variables") {
		t.Errorf("warnings = %v", warnings)
	}
}

func TestFindRejectsPackageMain(t *testing.T) {
	fileSet, files, info := checkRoute(t, "package main\n")

	_, _, problems := Find(fileSet, files, info)

	if len(problems) != 1 || !strings.Contains(problems[0].Error(), "cannot be package main") {
		t.Errorf("problems = %v", problems)
	}
}

func TestMethodRankFollowsHTTPOrder(t *testing.T) {
	if methodRank("GET") >= methodRank("POST") || methodRank("DELETE") >= methodRank("OPTIONS") || methodRank("TRACE") != -1 {
		t.Error("methodRank does not follow methodOrder")
	}
}
