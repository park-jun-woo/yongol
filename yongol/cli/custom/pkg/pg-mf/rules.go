package pgmf

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodePGMFV001, Detect: pgmfv001UnknownUserTable},
	{ID: CodePGMFV002, Detect: pgmfv002UnknownClaimColumn},
	{ID: CodePGMFV003, Detect: pgmfv003ClaimColumnType},
	{ID: CodePGMFV004, Detect: pgmfv004RoleCheckValues},
	{ID: CodePGMFV005, Detect: pgmfv005UnknownKeyTable},
	{ID: CodePGMFV006, Detect: pgmfv006KeyTableColumn},
}
