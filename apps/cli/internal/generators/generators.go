// Package generators holds the types every generation step shares.
package generators

// Warning is one thing nxtgo could not type exactly, reported against a route file and method.
type Warning struct {
	File    string
	Method  string
	Message string
	Hint    string
}

// Result is the generated files, keyed by path relative to the output folder.
type Result struct {
	Files    map[string][]byte
	Warnings []Warning
	// Routes counts the URL paths and Types counts the named types declared.
	Routes int
	Types  int
}
