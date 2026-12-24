package huoa

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeHUOAV001, Detect: huoav001NoOperation},
	{ID: CodeHUOAV002, Detect: huoav002StatusNotDeclared},
	{ID: CodeHUOAV003, Detect: huoav003BodyKeyNotInSchema},
	{ID: CodeHUOAV004, Detect: huoav004BodyMissing},
	{ID: CodeHUOAV005, Detect: huoav005RequiredKeyMissing},
	{ID: CodeHUOAV006, Detect: huoav006JSONPathUnreachable},
	{ID: CodeHUOAV007, Detect: huoav007SmokeMissesOperation},
	{ID: CodeHUOAV008, Detect: huoav008NoSmoke},
	{ID: CodeHUOAL001, Detect: huoal001StatusUntested},
	{ID: CodeHUOAL002, Detect: huoal002NoCredential},
}
