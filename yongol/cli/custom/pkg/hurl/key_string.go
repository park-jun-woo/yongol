//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what keyString — 헤더 이름·캡처 이름 등의 키(글과 자리표시자). 비었거나 "["로 시작하면 회복 불가
package hurl

// keyString reads a key: key characters, escapes and placeholders. An
// empty key, or one starting with "[" (a section header), fails
// non-recoverably with "expecting 'key-string'".
func keyString(r *reader) (Template, *parseError) {
	start := r.idx
	pos := r.here()
	var parts []TemplatePart
	for {
		save := r.idx
		p, err := parsePlaceholder(r)
		if err == nil {
			parts = append(parts, TemplatePart{Placeholder: &p})
			continue
		}
		if !err.recoverable {
			return Template{}, err
		}
		r.idx = save
		text, err := keyStringContent(r)
		if err != nil {
			return Template{}, err
		}
		if text == "" {
			break
		}
		parts = append(parts, TemplatePart{Text: text})
	}
	if len(parts) == 0 || (parts[0].Placeholder == nil && r.buf[start] == '[') {
		return Template{}, &parseError{pos: pos, kind: errExpecting, arg: "key-string"}
	}
	return Template{Pos: pos, Parts: parts}, nil
}
