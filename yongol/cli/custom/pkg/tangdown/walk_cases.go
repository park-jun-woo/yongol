//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what walkCases — 시작 사안부터 판정 참조를 따라가며 패키지별 사안을 한 번씩 방문한다
package tangdown

func walkCases(index map[string]caseAt, todo []string, seen map[string]bool, visit func(caseAt)) {
	for len(todo) > 0 {
		k := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		at, ok := index[k]
		if !ok || seen[k] {
			continue
		}
		seen[k] = true
		visit(at)
		todo = append(todo, at.refs()...)
	}
}
