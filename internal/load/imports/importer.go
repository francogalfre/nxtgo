package imports

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/packages"
)

type Importer map[string]*packages.Package

func (importer Importer) Import(importPath string) (*types.Package, error) {
	if importPath == "unsafe" {
		return types.Unsafe, nil
	}

	loadedPackage, found := importer[importPath]
	if !found || loadedPackage.Types == nil {
		return nil, fmt.Errorf("package %q was not loaded: check that it is in go.mod and the module cache", importPath)
	}

	return loadedPackage.Types, nil
}
