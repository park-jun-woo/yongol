//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what duplicateSection — 같은 철자의 요청 구역이 두 번이면 둘째 구역에서 회복 불가
package hurl

// duplicateSection fails on the second request section with a name already
// used. Names are compared as written: [Query] and [QueryStringParams] may
// both appear, as in hurl_core.
func duplicateSection(sections []Section) *parseError {
	seen := map[string]bool{}
	for _, s := range sections {
		if seen[s.Name] {
			return &parseError{pos: s.Pos, kind: errDuplicateSection}
		}
		seen[s.Name] = true
	}
	return nil
}
