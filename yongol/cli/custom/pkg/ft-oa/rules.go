package ftoa

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeFTOAV001, Detect: ftoav001OpNotInOpenAPI},
	{ID: CodeFTOAV002, Detect: ftoav002OperationNotInFeatures},
	{ID: CodeFTOAV003, Detect: ftoav003PublicSecurity},
}
