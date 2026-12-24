//ff:func feature=hurl type=parser control=sequence
//ff:what newline — "\r\n" 또는 "\n"을 읽는다. 아니면 회복 불가 "expecting 'newline'"
package hurl

// newline reads "\r\n" or "\n"; otherwise it fails non-recoverably.
func newline(r *reader) *parseError {
	pos := r.here()
	if tryLiteral(r, "\r\n") == nil {
		return nil
	}
	if literal(r, "\n") != nil {
		return &parseError{pos: pos, kind: errExpecting, arg: "newline"}
	}
	return nil
}
