//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what jsonStringTemplate — "..." JSON 문자열을 템플릿으로(JSON 이스케이프, 제어 글자는 회복 가능한 실패)
package hurl

// jsonStringTemplate reads a JSON string with JSON escapes and
// placeholders. A raw control character fails recoverably, as in
// hurl_core, which makes the enclosing JSON value fail as a whole.
func jsonStringTemplate(r *reader) (Template, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "\""); err != nil {
		return Template{}, err
	}
	var chars []encChar
	for {
		if c, ok := r.peek(); !ok || c == '"' {
			break
		}
		ch, err := jsonChar(r)
		if err != nil {
			return Template{}, err
		}
		chars = append(chars, ch)
	}
	end := r.here()
	if err := literal(r, "\""); err != nil {
		return Template{}, err
	}
	parts, err := templatize(r, chars, end)
	return Template{Pos: pos, Parts: parts}, err
}
