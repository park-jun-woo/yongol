//ff:func feature=hurl type=parser control=sequence
//ff:what expr — 자리표시자 안의 식(함수 newDate·newUuid 또는 변수 이름). 이름이 없으면 회복 불가
package hurl

// expr reads a placeholder expression: the function newDate or newUuid, or
// a variable name (letters, digits, '_', '-'). An empty name fails
// non-recoverably with "expecting a variable".
func expr(r *reader) (Placeholder, *parseError) {
	pos := r.here()
	name := r.readWhile(isIdentChar)
	if name == "newDate" || name == "newUuid" {
		return Placeholder{Pos: pos, Name: name, Function: true}, nil
	}
	if name == "" {
		return Placeholder{}, &parseError{pos: pos, kind: errTemplateVariable}
	}
	return Placeholder{Pos: pos, Name: name}, nil
}
