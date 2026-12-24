//ff:func feature=tangdown type=accessor control=iteration dimension=1
//ff:what Set.Checks — 파싱된 모든 문서의 흐름 문서의 자원 사안 판정(op → 전이·일반 공유 판정, 노드와 do 조건) — 전이 라벨 교차 검사 입력
package tangdown

// Checks returns, for every parsed document of s in path order, its
// CheckRef values (documents that failed to parse are skipped). Table is
// the resource document of s that declares the checked case.
func (s *Set) Checks() []CheckRef {
	owners := s.caseOwners()
	var out []CheckRef
	for _, d := range s.Docs {
		if d.AST != nil {
			out = append(out, d.checks(owners)...)
		}
	}
	return out
}
