//ff:func feature=tangdown type=util control=iteration dimension=2
//ff:what Set.endpointNames — 흐름 문서의 업무 이름(경로 순, 겹침 없이)
package tangdown

// endpointNames lists the endpoint names of the parsed flow documents of
// s in path then source order, each once.
func (s *Set) endpointNames() []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range s.Docs {
		if d.AST == nil || d.Kind != KindFlow {
			continue
		}
		for _, ep := range d.AST.Provides {
			if !seen[ep.Name] {
				seen[ep.Name] = true
				out = append(out, ep.Name)
			}
		}
	}
	return out
}
