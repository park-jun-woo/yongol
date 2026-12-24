//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.resultLast — from번 토큰에서 시작하는 결과 항목의 마지막 비주석 토큰 번호
package postgres

// resultLast returns the index of the last non-comment token of the
// result item starting at token from: the item ends before a "," / ")" /
// ";" at depth 0 or a clause keyword at depth 0 (FROM, WHERE, ...).
func (f *sourceFile) resultLast(from int) int {
	depth := 0
	last := from
	for i := from; i < len(f.tokens); i++ {
		t := f.tokens[i]
		if endsSpan(t, depth) || (depth == 0 && f.endsResult(i)) {
			return last
		}
		depth += parenDelta(t)
		if !isComment(t) {
			last = i
		}
	}
	return last
}
