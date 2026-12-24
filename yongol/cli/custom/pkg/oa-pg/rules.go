package oapg

// rules is the rule table: each rule's code constant and findings adapter, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeOAPGV001, Findings: oapgv001ColumnType},
	{ID: CodeOAPGV002, Findings: oapgv002OptionalNotNull},
	{ID: CodeOAPGV003, Findings: oapgv003GhostProperty},
	{ID: CodeOAPGV004, Findings: oapgv004MaxLength},
	{ID: CodeOAPGV005, Findings: oapgv005CheckEnum},
	{ID: CodeOAPGV006, Findings: oapgv006DivergentResponse},
	{ID: CodeOAPGV007, Findings: oapgv007EnumNoCheck},
	{ID: CodeOAPGL001, Findings: oapgl001InlineResponse},
	{ID: CodeOAPGL002, Findings: oapgl002ColumnMissing},
}
