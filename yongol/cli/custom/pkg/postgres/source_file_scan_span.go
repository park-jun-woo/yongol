//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.scanSpan — 토큰 from부터 목록 요소 하나의 끝(마지막 비주석 토큰)과 멈춘 토큰을 찾는다
package postgres

// scanSpan walks tokens from index from, tracking parentheses, until a
// list separator at depth 0 (",", ")" or ";") or a token starting at or
// after stopOffset. It returns the index of the last non-comment token
// inside the span (-1 if none) and the index of the token it stopped at
// (len(f.tokens) at end of input).
func (f *sourceFile) scanSpan(from, stopOffset int) (last, stop int) {
	depth := 0
	last = -1
	for i := from; i < len(f.tokens); i++ {
		t := f.tokens[i]
		if int(t.Start) >= stopOffset || endsSpan(t, depth) {
			return last, i
		}
		depth += parenDelta(t)
		if !isComment(t) {
			last = i
		}
	}
	return last, len(f.tokens)
}
