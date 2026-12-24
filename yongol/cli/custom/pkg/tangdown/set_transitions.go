//ff:func feature=tangdown type=accessor control=iteration dimension=1
//ff:what Set.Transitions — 파싱된 모든 문서의 상태 전이(테이블, 열, from, to) — features states 교차 검사 입력
package tangdown

// Transitions returns, for every parsed document of s in path order, its
// Transition values (documents that failed to parse are skipped).
func (s *Set) Transitions() []Transition {
	var out []Transition
	for _, d := range s.Docs {
		if d.AST != nil {
			out = append(out, d.transitions()...)
		}
	}
	return out
}
