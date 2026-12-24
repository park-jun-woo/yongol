//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.endpoints — 업무 이름 → 경로 순으로 모은 op·처리기 문서의 업무(문서, 경로, 위치)
package tangdown

// endpoints maps every endpoint name of the parsed flow documents of s to
// all occurrences in path order.
func (s *Set) endpoints() map[string][]endpointRef {
	out := map[string][]endpointRef{}
	for _, d := range s.Docs {
		if d.AST == nil || d.Kind != KindFlow {
			continue
		}
		for _, ep := range d.AST.Provides {
			out[ep.Name] = append(out[ep.Name], endpointRef{Doc: d, Path: d.Path, Pos: d.pos(ep.Line)})
		}
	}
	return out
}
