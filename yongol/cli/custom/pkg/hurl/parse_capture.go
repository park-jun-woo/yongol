//ff:func feature=hurl type=parser control=sequence
//ff:what capture — [Captures] 한 줄("이름: 쿼리 필터*"). 이름이나 ":"가 없으면 회복 가능
package hurl

// parseCapture reads one [Captures] line.
func parseCapture(r *reader) (Capture, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	pos := r.here()
	name, err := keyColon(r)
	if err != nil {
		return Capture{}, err
	}
	q, err := parseQuery(r)
	if err != nil {
		return Capture{}, err
	}
	fs, err := filters(r)
	if err != nil {
		return Capture{}, err
	}
	if err := lineTerminator(r); err != nil {
		return Capture{}, err
	}
	return Capture{Pos: pos, Name: name, Query: q, Filters: fs}, nil
}
