//ff:func feature=hurl type=parser control=sequence
//ff:what reader.peekN — 커서부터 n글자(끝에서 잘림)를 읽지 않고 본다
package hurl

// peekN returns up to n runes from the cursor without advancing.
func (r *reader) peekN(n int) string {
	end := min(r.idx+n, len(r.buf))
	return string(r.buf[r.idx:end])
}
