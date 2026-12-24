//ff:func feature=hurl type=parser control=sequence
//ff:what jsonBoolean — JSON true/false
package hurl

// jsonBoolean reads "true" or "false".
func jsonBoolean(r *reader) (JSONValue, *parseError) {
	pos := r.here()
	start := r.idx
	if _, err := boolean(r); err != nil {
		return JSONValue{}, err
	}
	return JSONValue{Pos: pos, Kind: JSONBool, Text: r.readFrom(start)}, nil
}
