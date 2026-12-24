//ff:func feature=hurl type=parser control=sequence
//ff:what jsonPlaceholder — JSON 값 자리의 {{식}}
package hurl

// jsonPlaceholder reads a placeholder standing for a whole JSON value.
func jsonPlaceholder(r *reader) (JSONValue, *parseError) {
	pos := r.here()
	p, err := parsePlaceholder(r)
	if err != nil {
		return JSONValue{}, err
	}
	return JSONValue{Pos: pos, Kind: JSONPlaceholder, Placeholder: &p}, nil
}
