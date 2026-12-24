//ff:func feature=hurl type=parser control=sequence
//ff:what booleanOption — true/false 또는 {{식}} 옵션 값
package hurl

// booleanOption reads true, false or a placeholder.
func booleanOption(r *reader) (Value, *parseError) {
	start := r.idx
	if v, err := boolValue(r); err == nil {
		return v, nil
	}
	return placeholderFallback(r, start, "true|false")
}
