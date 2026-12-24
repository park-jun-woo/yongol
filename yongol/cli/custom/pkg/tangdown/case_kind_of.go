//ff:func feature=tangdown type=util control=sequence
//ff:what caseKindOf — 사안 이름 꼴로 전이를 가린다(아니면 빈 값 = 일반 공유 판정)
package tangdown

// caseKindOf classifies a resource case name: transition ("A → B") or ""
// for any other name (a general shared case). A case name carries no
// other meaning: a permission is judged by a tangstd policy rule, not by
// a name form.
func caseKindOf(name string) CaseKind {
	if _, _, ok := transitionName(name); ok {
		return CaseTransition
	}
	return ""
}
