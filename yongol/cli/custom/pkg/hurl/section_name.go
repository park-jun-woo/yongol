//ff:func feature=hurl type=parser control=sequence
//ff:what sectionName — "[이름]"의 이름. 이름이 없거나 "]"가 없으면 회복 가능(JSON 배열 본문일 수 있다)
package hurl

// sectionName reads "[name]" and returns name. An empty name or a missing
// "]" fails recoverably: the "[" may open a JSON array body.
func sectionName(r *reader) (string, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "["); err != nil {
		return "", err
	}
	name := r.readWhile(isAlphanumeric)
	if name == "" {
		return "", &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "a valid section name"}
	}
	if err := tryLiteral(r, "]"); err != nil {
		return "", err
	}
	return name, nil
}
