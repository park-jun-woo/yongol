//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what unquotedTemplate — 줄 끝·"#"·탭 앞까지의 템플릿(뒤 공백 제외). URL, 헤더 값 등
package hurl

// unquotedTemplate reads the rest of a value up to the end of the line, a
// comment "#", a tab or another control character, without its trailing
// spaces (the cursor stops after the last non-space character).
func unquotedTemplate(r *reader) (Template, *parseError) {
	startPos := r.here()
	var chars, spaces []encChar
	end := r.idx
	for {
		pos := r.here()
		c, s, err := anyChar(r, "#")
		if err != nil && err.recoverable {
			break
		}
		if err != nil {
			return Template{}, err
		}
		if s == " " {
			spaces = append(spaces, encChar{c: c, s: s, pos: pos})
			continue
		}
		chars = append(append(chars, spaces...), encChar{c: c, s: s, pos: pos})
		spaces = nil
		end = r.idx
	}
	r.idx = end
	parts, err := templatize(r, chars, r.posAt(end))
	return Template{Pos: startPos, Parts: parts}, err
}
