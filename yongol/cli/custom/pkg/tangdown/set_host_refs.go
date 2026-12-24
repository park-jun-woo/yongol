//ff:func feature=tangdown type=accessor control=iteration dimension=1
//ff:what Set.HostRefs — 파싱된 모든 문서의 host 함수 참조(참조 경로, 이름, 종류) — Registry 교차 검사 입력
package tangdown

// HostRefs returns, for every parsed document of s in path order, its
// HostRef values (documents that failed to parse are skipped).
func (s *Set) HostRefs() []HostRef {
	var out []HostRef
	for _, d := range s.Docs {
		if d.AST != nil {
			out = append(out, d.hostRefs()...)
		}
	}
	return out
}
