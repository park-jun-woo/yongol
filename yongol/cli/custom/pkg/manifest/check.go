//ff:func feature=manifest type=rule control=sequence
//ff:what Check — 파싱된 manifest를 규칙 표 전체로 검사한다
package manifest

// Check runs every manifest rule on a parsed document. Each detector supplies
// observations to a generated TANGDOWN case. Findings with cross-rule
// overrides also go through the invariant graph. Both paths produce the same
// diagnostic form, and so does a failure of the graph itself (MFV-056,
// an internal error): Check reports every problem as a diagnostic. doc
// must come from a parse without diagnostics.
func Check(doc *Document, opt Options) Report {
	return checkWith(rules, doc, opt)
}
