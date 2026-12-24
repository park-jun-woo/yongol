//ff:func feature=hurl type=parser control=sequence
//ff:what placeholderValue — {{식}}을 placeholder Value로
package hurl

// placeholderValue reads a placeholder standing for a whole value.
func placeholderValue(r *reader) (Value, *parseError) {
	pos := r.here()
	p, err := parsePlaceholder(r)
	if err != nil {
		return Value{}, err
	}
	return Value{Pos: pos, Kind: KindPlaceholder, Placeholder: &p}, nil
}
