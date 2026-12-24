//ff:func feature=hurl type=parser control=sequence
//ff:what filter — 필터 하나. 맞는 키워드가 없으면 회복 가능 "expecting 'filter'"
package hurl

// parseFilter reads one parseFilter.
func parseFilter(r *reader) (Filter, *parseError) {
	pos := r.here()
	name, args, err := keywordChoice(r, filterSpecs)
	if err != nil && err.recoverable {
		return Filter{}, &parseError{pos: err.pos, recoverable: true, kind: errExpecting, arg: "filter"}
	}
	if err != nil {
		return Filter{}, err
	}
	return Filter{Pos: pos, Name: name, Args: args}, nil
}
