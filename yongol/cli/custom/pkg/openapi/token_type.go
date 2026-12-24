package openapi

// tokenTypeKey is the operation extension that names the token an
// operation takes (GRAMMAR.md, x-yongol-token-type).
const tokenTypeKey = "x-yongol-token-type"

// Token types an operation may name: access is also what an operation
// without the extension takes, the others are the restricted tokens of an
// unfinished two-factor login.
const (
	tokenTypeAccess  = "access"
	tokenTypePending = "mfa_pending"
	tokenTypeSetup   = "mfa_setup"
)
