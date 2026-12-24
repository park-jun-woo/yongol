//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.caseIndex — 파싱된 모든 문서의 사안 색인(패키지 열쇠 + 사안 이름 → 사안과 문서, 앞선 것이 이긴다)
package tangdown

// caseIndex maps caseKey(package, name) of every case of the parsed
// documents of s to the case and its document. A case name is declared
// once per package (tangdown TGV-030); on a repeat the first in path order
// wins.
func (s *Set) caseIndex() map[string]caseAt {
	out := map[string]caseAt{}
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		for _, c := range d.AST.Cases {
			k := caseKey(d.packageKey(), c.Name)
			if _, ok := out[k]; !ok {
				out[k] = caseAt{Doc: d, Case: c}
			}
		}
	}
	return out
}
