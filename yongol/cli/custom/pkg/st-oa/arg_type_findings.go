//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what argTypeFindings — 호출 하나의 data-in 값 형을 op 인자 형과 맞춘다(블록 꼴은 이름마다, 맨 참조 꼴은 이벤트 속성마다 본문 필드와)
package stoa

import (
	"maps"
	"slices"
)

// argTypeFindings compares the value types of the data-in of u with the
// argument types of o: each entry of the object form with its parameter
// or body field, each property of a bare-form event payload with the body
// field of the same name.
func argTypeFindings(in *input, u use, o operation) []finding {
	var out []finding
	if ev := bareEvent(in, u); ev != nil {
		for _, name := range slices.Sorted(maps.Keys(ev.Properties)) {
			have, want := typeOf(fieldSchema(ev, name)), typeOf(fieldSchema(bodyOf(u, o), name))
			if !compatible(have, want, false, u, &o) {
				out = append(out, typeFinding(u.El.In.Pos, `event field "`+name+`" sent by `+u.Name, have, `request body field "`+name+`" of `+opLabel(o), want))
			}
		}
		return out
	}
	for _, e := range u.El.In.Entries {
		have := valueType(in, u.Scope, e.Value)
		want, param := argType(u, o, e.Name)
		if !compatible(have, want, param, u, &o) {
			out = append(out, typeFinding(e.Value.Pos, `data-in "`+e.Name+`" of `+u.Name, have, argWord(param)+` "`+e.Name+`" of `+opLabel(o), want))
		}
	}
	return out
}
