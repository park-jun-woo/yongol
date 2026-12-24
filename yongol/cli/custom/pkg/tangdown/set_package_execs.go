//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.PackageExecs — 참조 경로가 path인 패키지의 함수를 부르는 do 문장 전부(문서 순서)
package tangdown

// PackageExecs returns every do statement of s that calls a function of
// the package with the reference path path, in document order.
func (s *Set) PackageExecs(path string) []OpExec {
	var out []OpExec
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		for _, e := range d.execs() {
			if p, ok := d.seePath(funcAlias(e)); ok && p == path {
				out = append(out, OpExec{Doc: d, Exec: e, Package: p})
			}
		}
	}
	return out
}
