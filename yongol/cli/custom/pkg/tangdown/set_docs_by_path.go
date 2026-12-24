//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Set.docsByPath — 경로 → 문서 표(tangdown 패키지 검사 진단을 yongol 문서에 잇는다)
package tangdown

// docsByPath maps the path of every document of s, parsed or not, to the
// document.
func (s *Set) docsByPath() map[string]*Document {
	out := make(map[string]*Document, len(s.Docs))
	for _, d := range s.Docs {
		out[d.Path] = d
	}
	return out
}
