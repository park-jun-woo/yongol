//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.readKeys — 디렉터리(TANGDOWN 패키지)마다 문서들이 읽는 맥락 루트 키와, 자원 문서들이 읽는 키
package tangdown

import "path/filepath"

// readKeys returns, for every directory of a parsed document, the context
// root keys its documents read (Document.readKeys), and every key read by
// any document, true when a resource document reads it.
func (s *Set) readKeys() (map[string]map[string]bool, map[string]bool) {
	byDir, resource := map[string]map[string]bool{}, map[string]bool{}
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		dir := filepath.Dir(d.Path)
		if byDir[dir] == nil {
			byDir[dir] = map[string]bool{}
		}
		for k := range d.readKeys() {
			byDir[dir][k] = true
			resource[k] = resource[k] || d.Kind == KindResource
		}
	}
	return byDir, resource
}
