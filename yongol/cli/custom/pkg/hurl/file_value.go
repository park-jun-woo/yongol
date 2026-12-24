//ff:func feature=hurl type=parser control=sequence
//ff:what fileValue — "file,이름;" Value
package hurl

// fileValue reads "file," file name ";".
func fileValue(r *reader) (Value, *parseError) {
	pos := r.here()
	if err := tryLiteral(r, "file"); err != nil {
		return Value{}, err
	}
	if err := literal(r, ","); err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	name, err := filename(r, false)
	if err != nil {
		return Value{}, err
	}
	zeroOrMoreSpaces(r)
	if err := literal(r, ";"); err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindFile, Template: &name}, nil
}
