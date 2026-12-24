package csst

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeCSSTV001, Findings: csstv001UndeclaredClass},
	{ID: CodeCSSTL001, Findings: csstl001UnusedComponent},
	{ID: CodeCSSTL002, Findings: csstl002UnusedColor},
	{ID: CodeCSSTL003, Findings: csstl003UnusedFont},
}
