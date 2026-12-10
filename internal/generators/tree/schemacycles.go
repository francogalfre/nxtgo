package tree

import (
	"sort"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// cycleInfo says which declarations are recursive and which of those cannot have a schema.
type cycleInfo struct {
	// groups maps a recursive declaration to the id of its group, starting at 1.
	groups map[semantics.Key]int
	// opaque declarations are recursive and generic: a schema function cannot be annotated with its own type.
	opaque map[semantics.Key]bool
}

// findCycles groups the declarations that refer to themselves, directly or through each other (Tarjan).
func findCycles(declarations map[semantics.Key]semantics.Declaration) cycleInfo {
	info := cycleInfo{groups: map[semantics.Key]int{}, opaque: map[semantics.Key]bool{}}
	walk := &componentWalk{declarations: declarations, index: map[semantics.Key]int{}, low: map[semantics.Key]int{}, onStack: map[semantics.Key]bool{}, info: info}

	keys := make([]semantics.Key, 0, len(declarations))
	for key := range declarations {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(left, right int) bool { return keyLess(keys[left], keys[right]) })

	for _, key := range keys {
		if _, visited := walk.index[key]; !visited {
			walk.visit(key)
		}
	}

	return info
}

type componentWalk struct {
	declarations map[semantics.Key]semantics.Declaration
	index        map[semantics.Key]int
	low          map[semantics.Key]int
	onStack      map[semantics.Key]bool
	stack        []semantics.Key
	nextGroup    int
	info         cycleInfo
}

func (walk *componentWalk) visit(key semantics.Key) {
	walk.index[key] = len(walk.index) + 1
	walk.low[key] = walk.index[key]
	walk.stack = append(walk.stack, key)
	walk.onStack[key] = true

	for _, next := range declarationRefs(walk.declarations[key]) {
		if _, known := walk.declarations[next]; !known {
			continue
		}

		if _, visited := walk.index[next]; !visited {
			walk.visit(next)
			walk.low[key] = min(walk.low[key], walk.low[next])
		} else if walk.onStack[next] {
			walk.low[key] = min(walk.low[key], walk.index[next])
		}
	}

	if walk.low[key] == walk.index[key] {
		walk.close(key)
	}
}

func (walk *componentWalk) close(root semantics.Key) {
	var members []semantics.Key

	for {
		last := walk.stack[len(walk.stack)-1]
		walk.stack = walk.stack[:len(walk.stack)-1]
		walk.onStack[last] = false
		members = append(members, last)

		if last == root {
			break
		}
	}

	if len(members) == 1 && !refersTo(walk.declarations[root], root) {
		return
	}

	walk.nextGroup++

	for _, member := range members {
		walk.info.groups[member] = walk.nextGroup
		walk.info.opaque[member] = len(walk.declarations[member].Params) > 0
	}
}

func refersTo(declaration semantics.Declaration, target semantics.Key) bool {
	for _, key := range declarationRefs(declaration) {
		if key == target {
			return true
		}
	}

	return false
}

func declarationRefs(declaration semantics.Declaration) []semantics.Key {
	refs := semantics.Refs(semantics.Type{Kind: semantics.KindObject, Fields: declaration.Fields})

	return append(refs, semantics.Refs(declaration.Alias)...)
}

// definitionOrder puts each declaration after the ones it uses at load time; references inside a recursive group are lazy.
func definitionOrder(declarations []semantics.Declaration, info cycleInfo) []semantics.Declaration {
	byKey := map[semantics.Key]semantics.Declaration{}
	for _, declaration := range declarations {
		byKey[declaration.Key()] = declaration
	}

	visited := map[semantics.Key]bool{}

	var ordered []semantics.Declaration

	var place func(semantics.Declaration)

	place = func(declaration semantics.Declaration) {
		visited[declaration.Key()] = true

		for _, key := range declarationRefs(declaration) {
			dependency, inFile := byKey[key]
			sameGroup := info.groups[key] != 0 && info.groups[key] == info.groups[declaration.Key()]

			if inFile && !visited[key] && !sameGroup {
				place(dependency)
			}
		}

		ordered = append(ordered, declaration)
	}

	for _, declaration := range declarations {
		if !visited[declaration.Key()] {
			place(declaration)
		}
	}

	return ordered
}
