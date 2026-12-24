//ff:func feature=hurl type=parser control=sequence
//ff:what naturalValue — 0 이상 정수를 정수 Value로(nth 인자 등)
package hurl

// naturalValue reads a natural number as an integer Value.
func naturalValue(r *reader) (Value, *parseError) {
	start := r.idx
	pos := r.here()
	if _, err := natural(r); err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindInteger, Text: r.readFrom(start)}, nil
}
