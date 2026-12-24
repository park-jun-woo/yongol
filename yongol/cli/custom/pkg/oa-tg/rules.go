package oatg

// rules is the OpenAPI ↔ TANGDOWN cross rule table, in code order.
var rules = []rule{
	{ID: CodeOATGV001, Findings: oatgv001RequestNameUnknown},
	{ID: CodeOATGV002, Findings: oatgv002ResponseKeyUnknown},
	{ID: CodeOATGV003, Findings: oatgv003AnswerNotDeclared},
	{ID: CodeOATGV004, Findings: oatgv004RejectNotDeclared},
	{ID: CodeOATGV005, Findings: oatgv005RequiredKeyMissing},
	{ID: CodeOATGV006, Findings: oatgv006ResponseValueType},
	{ID: CodeOATGL001, Findings: oatgl001RequestUnread},
}
