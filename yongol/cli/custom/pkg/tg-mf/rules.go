package tgmf

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
// TGMFV-005 reads every app at once and is not here (CheckMFA).
var rules = []rule{
	{ID: CodeTGMFV001, Detect: tgmfv001UnknownClaim},
	{ID: CodeTGMFV002, Detect: tgmfv002UnknownRole},
	{ID: CodeTGMFV003, Detect: tgmfv003TokenClaimKey},
	{ID: CodeTGMFV004, Detect: tgmfv004BackendNotDeclared},
	{ID: CodeTGMFV006, Detect: tgmfv006MFARefresh},
}
