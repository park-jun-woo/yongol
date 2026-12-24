package stmf

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeSTMFV001, Detect: stmfv001ProtectedNoToken},
	{ID: CodeSTMFV002, Detect: stmfv002UnknownRole},
	{ID: CodeSTMFV003, Detect: stmfv003SessionField},
	{ID: CodeSTMFV004, Detect: stmfv004NoPage},
	{ID: CodeSTMFL001, Detect: stmfl001TokenUnused},
	{ID: CodeSTMFL002, Detect: stmfl002RefreshNotWritten},
}
