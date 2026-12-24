//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.seePath — 별칭의 참조 경로(tangdown:참조)를 찾는다
package tangdown

// seePath returns the path declared for alias in the document's
// tangdown:참조 section.
func (d *Document) seePath(alias string) (string, bool) {
	for _, s := range d.AST.Sees {
		if s.Alias == alias {
			return s.Package, true
		}
	}
	return "", false
}
