//ff:func feature=hurl type=parser control=sequence
//ff:what recoverable — 실패를 회복 가능으로 바꾼다
package hurl

// recoverable runs f and marks its failure recoverable.
func recoverable[T any](r *reader, f parseFn[T]) (T, *parseError) {
	v, err := f(r)
	if err != nil {
		return v, withRecoverable(err, true)
	}
	return v, nil
}
