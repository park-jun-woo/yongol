//ff:func feature=tangdown type=util control=selection
//ff:what Document.caseRefKey — 문서가 쓰는 사안 참조(별칭, 이름)의 사안 색인 열쇠(같은 패키지나 자원 문서 패키지 ..만, 다른 것은 false)
package tangdown

import "path/filepath"

// caseRefKey returns the case index key of the case name the document d
// uses with alias: no alias is a case of d's own package, an alias of the
// resource documents' package ".." a resource case. Any other alias
// (a Go or user package) and an empty name give false.
func (d *Document) caseRefKey(alias, name string) (string, bool) {
	if name == "" {
		return "", false
	}
	if alias == "" {
		return caseKey(d.packageKey(), name), true
	}
	if p, ok := d.seePath(alias); ok && pathClass(p) == classDoc {
		return caseKey(filepath.Join(d.packageKey(), filepath.FromSlash(p)), name), true
	}
	return "", false
}
