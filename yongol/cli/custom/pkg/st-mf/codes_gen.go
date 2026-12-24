// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package stmf

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeSTMFV001 = "STMFV-001" // a bearer or hybrid app's pages call an operation that needs a token, but no action saves the token to ctx["session"][token_field]
	CodeSTMFV002 = "STMFV-002" // a data-roles value of the sitemap or a page root is not a role of manifest.yaml
	CodeSTMFV003 = "STMFV-003" // an action writes a ctx["session"] field that is neither frontend.auth.token_field nor refresh_field
	CodeSTMFV004 = "STMFV-004" // the frontend is on, but an app's frontend folder has no STML page
	CodeSTMFL001 = "STMFL-001" // a bearer or hybrid app saves the token but nothing uses it, or has sign-in pages but never saves the token
	CodeSTMFL002 = "STMFL-002" // frontend.auth.refresh_field is declared, but an app that saves the token never writes ctx["session"][refresh_field]
)
