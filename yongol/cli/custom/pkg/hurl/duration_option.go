//ff:func feature=hurl type=parser control=sequence
//ff:what durationOption — 기간 또는 {{식}} 옵션 값(delay, connect-timeout, retry-interval)
package hurl

// durationOption reads a duration or a placeholder. A bad unit is a
// non-recoverable failure and does not fall back.
func durationOption(r *reader) (Value, *parseError) {
	start := r.idx
	v, err := duration(r)
	if err == nil {
		return v, nil
	}
	if !err.recoverable {
		return Value{}, err
	}
	return placeholderFallback(r, start, "integer")
}
