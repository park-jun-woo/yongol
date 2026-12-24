package ftpg

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeFTPGV001, Detect: ftpgv001UnknownTable},
	{ID: CodeFTPGV002, Detect: ftpgv002MissingForeignKey},
	{ID: CodeFTPGV003, Detect: ftpgv003InitialDefault},
}
