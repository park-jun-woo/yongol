//ff:func feature=hurl type=util control=sequence
//ff:what stringValue — 템플릿을 문자열 Value로 감싼다
package hurl

// stringValue wraps a template as a string Value.
func stringValue(t Template) Value {
	return Value{Pos: t.Pos, Kind: KindString, Template: &t}
}
