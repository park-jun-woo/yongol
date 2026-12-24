//ff:func feature=hurl type=parser control=sequence
//ff:what countOption — -1 이상 정수(-1은 무한) 또는 {{식}} 옵션 값(repeat, retry, max-redirs)
package hurl

// countOption reads an integer >= -1 (-1 is infinite) or a placeholder.
func countOption(r *reader) (Value, *parseError) {
	start := r.idx
	pos := r.here()
	if n, err := nonRecoverable(r, integer); err == nil && n >= -1 {
		return Value{Pos: pos, Kind: KindInteger, Text: r.readFrom(start)}, nil
	}
	return placeholderFallback(r, start, "integer >= -1")
}
