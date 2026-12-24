//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what reader.peekIf — 커서부터 조건에 맞는 첫 글자를 읽지 않고 찾는다
package hurl

// peekIf returns the first rune from the cursor on that satisfies pred,
// without advancing; ok is false when none does.
func (r *reader) peekIf(pred func(rune) bool) (rune, bool) {
	for _, c := range r.buf[r.idx:] {
		if pred(c) {
			return c, true
		}
	}
	return 0, false
}
