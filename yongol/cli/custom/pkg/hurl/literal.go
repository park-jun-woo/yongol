//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what literal — 정해진 글을 읽는다. 어긋나면 시작 위치에서 회복 불가 "expecting 's'"
package hurl

// literal reads s. On a mismatch or the end of the text it fails
// non-recoverably at the start position, the cursor left where reading
// stopped.
func literal(r *reader, s string) *parseError {
	start := r.here()
	for _, want := range s {
		got, ok := r.read()
		if !ok || got != want {
			return &parseError{pos: start, kind: errExpecting, arg: s}
		}
	}
	return nil
}
