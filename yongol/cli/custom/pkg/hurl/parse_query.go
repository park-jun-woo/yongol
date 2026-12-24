//ff:func feature=hurl type=parser control=sequence
//ff:what query — 쿼리 하나(status, header "X", jsonpath "$.a", cookie "n[Value]", ...). 없으면 회복 가능
package hurl

// parseQuery reads one parseQuery.
func parseQuery(r *reader) (Query, *parseError) {
	pos := r.here()
	name, args, err := keywordChoice(r, querySpecs)
	if err != nil {
		return Query{}, err
	}
	return Query{Pos: pos, Type: name, Args: args}, nil
}
