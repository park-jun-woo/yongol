//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-032 — 맥락 키·do 인자·출력 이름·규칙 경로 단계가 소문자 kebab-case가 아니다
package tangdown

import "fmt"

// tg37KebabKey finds names that are not lower kebab-case where the
// profile fixes that case (GRAMMAR.md): the keys and argument and output
// names of every do statement (execKeyNames), and the steps under the
// root of every rule path (claim fields, request fields and row columns
// are the kebab-case form of their SSOT names). Roots are YGV-029's.
func tg37KebabKey(d *Document) []finding {
	var out []finding
	for _, e := range d.execs() {
		for _, n := range execKeyNames(e) {
			if !isKebab(n) {
				out = append(out, finding{At: stmtSpan(e.Line, e.Col, e.EndLine, e.EndCol), Message: fmt.Sprintf("%q in the do statement of %s is not lower kebab-case", n, execOwner(e)), Advice: "Write context keys and argument and output names in lower kebab-case (org-id, user-agent)"})
			}
		}
	}
	for _, r := range d.references() {
		for _, s := range r.Steps[1:] {
			if r.Site == "rule" && !isKebab(s) {
				out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("path step %q (in rule %q) is not lower kebab-case", s, r.Owner), Advice: "Write the field in lower kebab-case: the SSOT name with _ or capitals turned into - (org_id → org-id)"})
			}
		}
	}
	return out
}
