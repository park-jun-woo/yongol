//ff:func feature=hurl type=parser control=sequence
//ff:what base64Value — "base64,글;" Value(Text는 "," 뒤 공백을 뺀 원문)
package hurl

// base64Value reads "base64," base64 text ";". Text is the encoded text as
// written (inner whitespace included).
func base64Value(r *reader) (Value, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "base64"); err != nil {
		return Value{}, err
	}
	if err := literal(r, ","); err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	start := r.idx
	base64Text(r)
	text := r.readFrom(start)
	zeroOrMoreSpaces(r)
	if err := literal(r, ";"); err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindBase64, Text: text}, nil
}
