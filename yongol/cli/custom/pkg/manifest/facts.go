//ff:type feature=manifest type=model
//ff:what Facts — 그래프와 단순 경로가 함께 읽는, 한 곳에서 계산한 사실(규칙별 발견, 면제 조건, 면제 목록)
package manifest

// Facts is computed once per check by collectFacts and is the only ground
// the judgment reads. It is typed: no string-keyed bag of values.
type Facts struct {
	Findings map[RuleID][]Finding // detector output per rule
	Cond     Conditions           // exemption conditions
	Waived   map[RuleID]string    // lint rules waived by the project, with the reason
}
