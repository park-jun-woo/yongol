//ff:func feature=manifest type=helper control=sequence
//ff:what mrEntry — rate_limit 항목 값을 돌려준다(값이 nil이면 영 값)
package manifest

// mrEntry dereferences a rate_limit entry; a nil entry (`Login:` with no
// value) reads as the zero RateLimit.
func mrEntry(r *RateLimit) RateLimit {
	if r == nil {
		return RateLimit{}
	}
	return *r
}
