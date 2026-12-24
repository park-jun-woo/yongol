//ff:func feature=tangdown type=util control=iteration dimension=3
//ff:what Set.endpointExecs — 패키지와 이름으로 정한 업무(caseKey)의 do 문장 가운데 함수를 부르는 것
package tangdown

// endpointExecs lists the do statements that call a function in the
// endpoints with the key key (caseKey of package and endpoint name).
func (s *Set) endpointExecs(key string) []OpExec {
	var out []OpExec
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		for _, ep := range d.AST.Provides {
			if caseKey(d.packageKey(), ep.Name) != key {
				continue
			}
			for _, e := range ep.Execs {
				if e.Func != nil {
					p, _ := d.seePath(e.Func.Alias)
					out = append(out, OpExec{Doc: d, Exec: e, Package: p})
				}
			}
		}
	}
	return out
}
