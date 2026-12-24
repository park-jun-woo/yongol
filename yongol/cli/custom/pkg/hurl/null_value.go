//ff:func feature=hurl type=parser control=sequence
//ff:what nullValue — null을 null Value로
package hurl

// nullValue reads "null".
func nullValue(r *reader) (Value, *parseError) {
	pos := r.here()
	if _, err := null(r); err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindNull, Text: "null"}, nil
}
