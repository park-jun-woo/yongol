//ff:func feature=hurl type=parser control=sequence
//ff:what assert — [Asserts] 한 줄("쿼리 필터* 술어"). 쿼리가 없으면 회복 가능
package hurl

// parseAssert reads one [Asserts] line.
func parseAssert(r *reader) (Assert, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	pos := r.here()
	q, err := parseQuery(r)
	if err != nil {
		return Assert{}, err
	}
	fs, err := filters(r)
	if err != nil {
		return Assert{}, err
	}
	if _, err := oneOrMoreSpaces(r); err != nil {
		return Assert{}, err
	}
	p, err := parsePredicate(r)
	if err != nil {
		return Assert{}, err
	}
	if err := lineTerminator(r); err != nil {
		return Assert{}, err
	}
	return Assert{Pos: pos, Query: q, Filters: fs, Predicate: p}, nil
}
