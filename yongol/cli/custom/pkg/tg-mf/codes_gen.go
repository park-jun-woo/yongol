// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package tgmf

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeTGMFV001 = "TGMFV-001" // context path 맥락["current-claim"]["x"] reads a claim that backend.auth.claims does not declare (x is no claim key in kebab-case)
	CodeTGMFV002 = "TGMFV-002" // rule using policy.IsInRole names a role literal that is neither in the manifest roles nor a reserved role (guest, signed, admin)
	CodeTGMFV003 = "TGMFV-003" // claims object of auth.IssueToken or auth.RefreshToken writes a key that backend.auth.claims does not declare
	CodeTGMFV004 = "TGMFV-004" // TANGDOWN document refers to tangstd/session, tangstd/cache or tangstd/file, but manifest.yaml has no session:, cache: or file: block for it
)
