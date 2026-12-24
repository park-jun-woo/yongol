//ff:func feature=hurl type=parser control=sequence
//ff:what boolValue — true/false를 bool Value로
package hurl

// boolValue reads "true" or "false".
func boolValue(r *reader) (Value, *parseError) {
	pos := r.here()
	start := r.idx
	if _, err := boolean(r); err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindBool, Text: r.readFrom(start)}, nil
}
