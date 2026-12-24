//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.reachedCases — op·처리기 문서가 판정하는 자원 사안 이름들(자기 사안과 do 조건에서 판정 노드를 따라 같은 패키지·자원 문서로 이어서)
package tangdown

// reachedCases returns the names of the resource cases the operation or
// handler document d judges: starting from its own cases and the
// conditions of its do statements, every case a checking node uses is
// followed - a case of the same package (another document of the feature
// directory, or a resource case using another resource case) or a case of
// the resource documents through the ".." alias. index is Set.caseIndex.
func (d *Document) reachedCases(index map[string]caseAt) map[string]bool {
	var todo []string
	for _, c := range d.AST.Cases {
		todo = append(todo, caseKey(d.packageKey(), c.Name))
	}
	for _, e := range d.execs() {
		if k, ok := d.caseRefKey(e.NodeAlias, e.Node); ok {
			todo = append(todo, k)
		}
	}
	out := map[string]bool{}
	walkCases(index, todo, map[string]bool{}, func(at caseAt) {
		if at.Doc.Kind == KindResource {
			out[caseKey(at.Doc.AST.Subject, at.Case.Name)] = true
		}
	})
	return out
}
