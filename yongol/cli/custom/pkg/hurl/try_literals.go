//ff:func feature=hurl type=parser control=sequence
//ff:what tryLiterals — 두 글 중 맞는 것을 읽어 돌려준다. 둘 다 아니면 회복 가능한 실패
package hurl

// tryLiterals reads s1 or else s2 and returns the one read. When neither
// matches it rewinds and fails recoverably.
func tryLiterals(r *reader, s1, s2 string) (string, *parseError) {
	start := r.idx
	pos := r.here()
	if literal(r, s1) == nil {
		return s1, nil
	}
	r.idx = start
	if literal(r, s2) == nil {
		return s2, nil
	}
	r.idx = start
	return "", &parseError{pos: pos, recoverable: true, kind: errExpecting, arg: "<" + s1 + "> or <" + s2 + ">"}
}
