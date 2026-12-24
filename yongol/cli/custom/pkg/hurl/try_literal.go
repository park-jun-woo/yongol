//ff:func feature=hurl type=parser control=sequence
//ff:what tryLiteral — literal을 시도하고, 어긋나면 커서를 되돌려 회복 가능한 실패
package hurl

// tryLiteral reads s; on a mismatch it rewinds and fails recoverably.
func tryLiteral(r *reader, s string) *parseError {
	start := r.idx
	if err := literal(r, s); err != nil {
		r.idx = start
		return withRecoverable(err, true)
	}
	return nil
}
