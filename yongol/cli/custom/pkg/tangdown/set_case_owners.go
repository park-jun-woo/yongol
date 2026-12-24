//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.caseOwners — 자원 문서 사안 이름 → 그 사안을 선언한 자원 문서 이름(services 패키지 안에서 사안 이름은 유일, tangdown TGV-030)
package tangdown

// caseOwners maps every case name of the parsed resource documents of s
// to the name of the document declaring it. The resource documents are
// one TANGDOWN package, so a case name is declared once (tangdown TGV-030); on
// a repeat the first document in path order owns it.
func (s *Set) caseOwners() map[string]string {
	out := map[string]string{}
	for _, d := range s.Docs {
		if d.AST == nil || d.Kind != KindResource {
			continue
		}
		for _, c := range d.AST.Cases {
			if _, ok := out[caseKey(d.packageKey(), c.Name)]; !ok {
				out[caseKey(d.packageKey(), c.Name)] = d.AST.Subject
			}
		}
	}
	return out
}
