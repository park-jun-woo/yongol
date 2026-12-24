//ff:func feature=hurl type=parser control=sequence
//ff:what delimitedTemplate — 여는·닫는 구분자 사이의 템플릿("..." 또는 `...`)
package hurl

// delimitedTemplate reads delim, template characters not in except, and
// delim again. A missing opening delimiter fails recoverably; a missing
// closing one non-recoverably. Pos is the opening delimiter.
func delimitedTemplate(r *reader, delim, except string) (Template, *parseError) {
	startPos := r.here()
	if err := tryLiteral(r, delim); err != nil {
		return Template{}, err
	}
	chars, err := delimitedChars(r, except)
	if err != nil {
		return Template{}, err
	}
	end := r.here()
	if err := literal(r, delim); err != nil {
		return Template{}, err
	}
	parts, err := templatize(r, chars, end)
	return Template{Pos: startPos, Parts: parts}, err
}
