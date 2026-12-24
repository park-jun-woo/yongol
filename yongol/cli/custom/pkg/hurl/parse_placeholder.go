//ff:func feature=hurl type=parser control=sequence
//ff:what placeholder — "{{ 식 }}"을 읽는다("{{"가 없으면 회복 가능, "}}"가 없으면 회복 불가)
package hurl

// parsePlaceholder reads "{{ expr }}".
func parsePlaceholder(r *reader) (Placeholder, *parseError) {
	if err := tryLiteral(r, "{{"); err != nil {
		return Placeholder{}, err
	}
	zeroOrMoreSpaces(r)
	p, err := expr(r)
	if err != nil {
		return Placeholder{}, err
	}
	zeroOrMoreSpaces(r)
	if err := literal(r, "}}"); err != nil {
		return Placeholder{}, err
	}
	return p, nil
}
