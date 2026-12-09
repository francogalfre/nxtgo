// Package wizard holds what the first-run questions share.
package wizard

// AllScopeWarning is shown when the user chooses every exported struct.
const AllScopeWarning = "scope all includes every exported struct of the packages your routes import, " +
	"which may expose database models and internal fields to the frontend"
