//ff:func feature=manifest type=util control=sequence
//ff:what boolOr — 선언된 *bool 값, 없으면 기본값
package manifest

// boolOr returns *b, or def when b is nil.
func boolOr(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}
