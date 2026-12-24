//ff:func feature=stoa type=rule control=iteration dimension=1
//ff:what STOAV-019 — 컴포넌트 data-in 값 형이 계약의 prop 형과 맞지 않는다($ref prop은 OpenAPI 스키마의 형)
package stoa

// stoav019PropType reports every data-in value of a component whose type
// does not fit the prop type of its contract. A $ref prop has the type of
// the OpenAPI schema it names, which is why this is checked here and not
// in STML.
func stoav019PropType(in *input) []finding {
	var out []finding
	for _, u := range in.Comps {
		c := u.Scope.Contracts[u.Name]
		if c == nil || u.El.In == nil {
			continue
		}
		for _, e := range u.El.In.Entries {
			have := valueType(in, u.Scope, e.Value)
			want := typeOf(contractSchema(in.Docs[u.Scope.App], c.Props[e.Name]))
			if !compatible(have, want, false, u, nil) {
				out = append(out, typeFinding(e.Value.Pos, `data-in "`+e.Name+`" of component `+u.Name, have, `prop "`+e.Name+`" of components/`+u.Name+".yaml", want))
			}
		}
	}
	return out
}
