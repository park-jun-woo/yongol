//ff:func feature=hurl type=parser control=sequence
//ff:what nonRecoverable — 실패를 회복 불가로 바꾼다
package hurl

// nonRecoverable runs f and marks its failure non-recoverable.
func nonRecoverable[T any](r *reader, f parseFn[T]) (T, *parseError) {
	v, err := f(r)
	if err != nil {
		return v, withRecoverable(err, false)
	}
	return v, nil
}
