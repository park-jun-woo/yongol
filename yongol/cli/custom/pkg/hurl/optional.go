//ff:func feature=hurl type=parser control=sequence
//ff:what optional — 회복 가능한 실패면 커서를 되돌리고 없음(ok=false)
package hurl

// optional runs f; a recoverable failure rewinds the cursor and yields
// ok=false, a non-recoverable one is returned.
func optional[T any](r *reader, f parseFn[T]) (T, bool, *parseError) {
	start := r.idx
	v, err := f(r)
	if err == nil {
		return v, true, nil
	}
	var zero T
	if err.recoverable {
		r.idx = start
		return zero, false, nil
	}
	return zero, false, err
}
