//ff:func feature=tangdown type=accessor control=iteration dimension=1
//ff:what Set.References — 파싱된 모든 문서의 Context 경로 참조(뿌리, 단계, 자리) — manifest·OpenAPI·DDL·Models 교차 검사 입력
package tangdown

// References returns, for every parsed document of s in path order, its
// Reference values (documents that failed to parse are skipped).
func (s *Set) References() []Reference {
	var out []Reference
	for _, d := range s.Docs {
		if d.AST != nil {
			out = append(out, d.references()...)
		}
	}
	return out
}
