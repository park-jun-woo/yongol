//ff:func feature=hurl type=parser control=sequence
//ff:what jsonNull — JSON null
package hurl

// jsonNull reads "null".
func jsonNull(r *reader) (JSONValue, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "null"); err != nil {
		return JSONValue{}, err
	}
	return JSONValue{Pos: pos, Kind: JSONNull, Text: "null"}, nil
}
