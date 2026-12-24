//go:build ignore

// 지울 파일: YGV-030 은퇴(판정 대상 사안은 tangdown 패키지 검사가 TGV-009·TGV-028로 알린다, 2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.resourceCases — 자원 문서 주제별 사안 이름 집합
package tangdown

// resourceCases maps the subject of every parsed resource document to the
// set of its case names.
func (s *Set) resourceCases() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, d := range s.Docs {
		if d.AST == nil || d.Kind != KindResource {
			continue
		}
		cases := map[string]bool{}
		for _, c := range d.AST.Cases {
			cases[c.Name] = true
		}
		out[d.AST.Subject] = cases
	}
	return out
}
