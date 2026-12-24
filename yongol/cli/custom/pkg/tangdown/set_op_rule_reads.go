//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.OpRuleReads — 업무 op의 판정이 읽는 맥락 경로: 자기 문서의 규칙과 사안 전부, 닿는 do의 조건에서 이어지는 다른 문서의 사안. 객체·배열 안쪽까지
package tangdown

// OpRuleReads returns the context reads of the rules the operation op
// judges with, as references of op (Doc) at the place they are written:
// every rule and case of its own flow document, and the cases of any
// document that the conditions of its do statements (OpExecs) reach. Other
// cases of a reached document belong to other operations and are left out.
func (s *Set) OpRuleReads(op string) []Reference {
	var out []Reference
	var todo []string
	for _, d := range s.Docs {
		if d.AST == nil || d.Kind != KindFlow || d.AST.Subject != op {
			continue
		}
		out = append(out, d.deepRuleReferences(op, d.AST.Rules)...)
		for _, c := range d.AST.Cases {
			todo = append(todo, caseKey(d.packageKey(), c.Name))
		}
	}
	for _, e := range s.OpExecs(op) {
		if k, ok := e.Doc.caseRefKey(e.Exec.NodeAlias, e.Exec.Node); ok {
			todo = append(todo, k)
		}
	}
	walkCases(s.caseIndex(), todo, map[string]bool{}, func(at caseAt) {
		out = append(out, at.Doc.deepRuleReferences(op, at.rules())...)
	})
	return uniqueReferences(out)
}
