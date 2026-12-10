// Package configuration holds the answers nxtgo saves under the "nxtgo" key of package.json.
package configuration

const (
	ScopeRoutes = "routes"
	ScopeAll    = "all"
)

// Config is the saved answers; the field order is the order written to package.json.
type Config struct {
	In      string `json:"in"`
	Out     string `json:"out"`
	Zod     bool   `json:"zod"`
	Scope   string `json:"scope"`
	Scripts bool   `json:"scripts"`
}

func Defaults() Config {
	return Config{In: "app", Out: "types/go", Scope: ScopeRoutes, Scripts: true}
}

// Overrides are the command line flags; zero values mean the flag was not given.
type Overrides struct {
	In  string
	Out string
	Zod *bool
	All bool
}

// Merge applies the flags over the saved config.
func Merge(saved Config, overrides Overrides) Config {
	if overrides.In != "" {
		saved.In = overrides.In
	}

	if overrides.Out != "" {
		saved.Out = overrides.Out
	}

	if overrides.Zod != nil {
		saved.Zod = *overrides.Zod
	}

	if overrides.All {
		saved.Scope = ScopeAll
	}

	return saved
}
