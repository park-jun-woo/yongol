package mopg

// rules is the rule table: each rule's code constant and findings adapter, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeMOPGV001, Findings: mopgv001UnknownTable},
	{ID: CodeMOPGV002, Findings: mopgv002UnknownResultColumn},
	{ID: CodeMOPGL001, Findings: mopgl001StarSensitive},
	{ID: CodeMOPGL002, Findings: mopgl002UnusedTable},
}
