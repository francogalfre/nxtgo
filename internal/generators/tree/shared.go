package tree

import (
	"sort"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

type sharedFile struct {
	path         string
	declarations []semantics.Declaration
	table        *namer
}

type sharedSet struct {
	byPackage map[string]*sharedFile
	// declared is the name each declaration has inside its own shared file.
	declared     map[semantics.Key]string
	declarations map[semantics.Key]semantics.Declaration
}

func sharedFiles(collected []routeTypes, extra []semantics.Declaration) *sharedSet {
	set := &sharedSet{
		byPackage:    map[string]*sharedFile{},
		declared:     map[semantics.Key]string{},
		declarations: map[semantics.Key]semantics.Declaration{},
	}

	names := map[string]string{}

	for _, route := range collected {
		for _, declaration := range route.declarations {
			if declaration.Package != route.localPackage {
				set.add(declaration, names)
			}
		}
	}

	for _, declaration := range extra {
		set.add(declaration, names)
	}

	assignPaths(set, names)
	set.nameDeclarations()

	return set
}

func (set *sharedSet) add(declaration semantics.Declaration, names map[string]string) {
	set.declarations[declaration.Key()] = declaration
	names[declaration.Package] = declaration.PackageName
	set.byPackage[declaration.Package] = &sharedFile{}
}

func (set *sharedSet) nameDeclarations() {
	for key, declaration := range set.declarations {
		file := set.byPackage[key.Package]
		file.declarations = append(file.declarations, declaration)
	}

	for _, file := range set.byPackage {
		sort.Slice(file.declarations, func(left, right int) bool {
			return file.declarations[left].Name < file.declarations[right].Name
		})
		file.table = newNamer(nil)

		for _, declaration := range file.declarations {
			set.declared[declaration.Key()] = file.table.claim(declaration)
		}
	}
}

// assignPaths names each shared file after its package, and after more of its path when packages share a name.
func assignPaths(set *sharedSet, names map[string]string) {
	byName := map[string][]string{}

	for packagePath, name := range names {
		byName[name] = append(byName[name], packagePath)
	}

	for name, packagePaths := range byName {
		sort.Strings(packagePaths)

		if len(packagePaths) == 1 {
			set.byPackage[packagePaths[0]].path = "shared/" + name + ".ts"

			continue
		}

		for _, packagePath := range packagePaths {
			set.byPackage[packagePath].path = "shared/" + uniqueSuffix(packagePath, packagePaths) + ".ts"
		}
	}
}

func uniqueSuffix(packagePath string, group []string) string {
	for count := 2; ; count++ {
		candidate := lastSegments(packagePath, count)
		unique := true

		for _, other := range group {
			if other != packagePath && lastSegments(other, count) == candidate {
				unique = false
			}
		}

		if unique || count > 32 {
			return candidate
		}
	}
}
