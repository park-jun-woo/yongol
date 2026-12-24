//ff:func feature=hurl type=parser control=sequence
//ff:what naturalOption — 0 이상 정수 또는 {{식}} 옵션 값(limit-rate)
package hurl

// naturalOption reads a natural number or a placeholder.
func naturalOption(r *reader) (Value, *parseError) {
	start := r.idx
	if v, err := naturalValue(r); err == nil {
		return v, nil
	}
	return placeholderFallback(r, start, "integer >= 0")
}
