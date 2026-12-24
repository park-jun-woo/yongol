//ff:func feature=hurl type=parser control=sequence
//ff:what placeholderFallback — 리터럴이 아니면 처음 자리로 돌아가 {{식}}을 읽는다. 실패는 회복 불가 "expecting 'want'"
package hurl

// placeholderFallback rewinds to start and reads a placeholder in place of
// a literal option value. Its failure becomes non-recoverable "expecting
// '<want>'".
func placeholderFallback(r *reader, start int, want string) (Value, *parseError) {
	r.idx = start
	v, err := placeholderValue(r)
	if err != nil {
		return Value{}, &parseError{pos: err.pos, kind: errExpecting, arg: want}
	}
	return v, nil
}
