//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what filename — 파일 이름(글과 자리표시자). 비었으면 "expecting a filename", "["로 시작하면 회복 불가
package hurl

// filename reads a file name: file name characters, escapes and
// placeholders. password selects the "cert" option form (see
// filenameEscapedChar).
func filename(r *reader, password bool) (Template, *parseError) {
	start := r.idx
	pos := r.here()
	var parts []TemplatePart
	for {
		p, err := parsePlaceholder(r)
		if err == nil {
			parts = append(parts, TemplatePart{Placeholder: &p})
			continue
		}
		if !err.recoverable {
			return Template{}, err
		}
		text, err := filenameContent(r, password)
		if err != nil {
			return Template{}, err
		}
		if text == "" {
			break
		}
		parts = append(parts, TemplatePart{Text: text})
	}
	if len(parts) == 0 {
		return Template{}, &parseError{pos: pos, kind: errFilename}
	}
	if parts[0].Placeholder == nil && r.buf[start] == '[' {
		return Template{}, &parseError{pos: pos, kind: errExpecting, arg: "filename"}
	}
	return Template{Pos: pos, Parts: parts}, nil
}
