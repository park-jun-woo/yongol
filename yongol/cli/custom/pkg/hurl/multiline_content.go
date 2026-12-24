//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what multilineContent — "```" 앞까지 내용을 템플릿으로 읽고 "```"를 읽는다
package hurl

// multilineContent reads the content up to "```" as a template, then the
// closing "```".
func multilineContent(r *reader, escape bool) (Template, *parseError) {
	pos := r.here()
	var chars []encChar
	for !atFence(r) {
		ch, ok := multilineChar(r, escape)
		if !ok {
			break
		}
		chars = append(chars, ch)
	}
	end := r.here()
	if err := literal(r, "```"); err != nil {
		return Template{}, err
	}
	parts, err := templatize(r, chars, end)
	return Template{Pos: pos, Parts: parts}, err
}
