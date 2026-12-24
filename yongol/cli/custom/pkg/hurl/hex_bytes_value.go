//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what hexBytesValue — "hex,숫자;" (숫자 개수가 홀수면 회복 불가)
package hurl

// hexBytesValue reads "hex," hex digits ";". Text is the digits.
func hexBytesValue(r *reader) (Value, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "hex"); err != nil {
		return Value{}, err
	}
	if err := literal(r, ","); err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	start := r.idx
	for c, ok := r.peek(); ok && hexDigitValue(c) >= 0; c, ok = r.peek() {
		r.idx++
	}
	if (r.idx-start)%2 == 1 {
		return Value{}, &parseError{pos: r.here(), kind: errOddNumberOfHexDigits}
	}
	text := r.readFrom(start)
	zeroOrMoreSpaces(r)
	if err := literal(r, ";"); err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindHex, Text: text}, nil
}
