package ftmf

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeFTMFV001, Detect: ftmfv001RateLimitKey},
}
