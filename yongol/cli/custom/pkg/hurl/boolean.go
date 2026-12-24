//ff:func feature=hurl type=parser control=sequence
//ff:what boolean — "true" 또는 "false". 둘 다 아니면 회복 가능한 "expecting 'true|false'"
package hurl

// boolean reads "true" or "false". Otherwise it fails recoverably (the
// cursor may have moved; callers that go on rewind it).
func boolean(r *reader) (bool, *parseError) {
	pos := r.here()
	if tryLiteral(r, "true") == nil {
		return true, nil
	}
	if literal(r, "false") != nil {
		return false, &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "true|false"}
	}
	return false, nil
}
