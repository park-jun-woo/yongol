//ff:func feature=postgres type=parser control=sequence
//ff:what findTarget — 주석이 뒤따르는 줄의 요소, 또는 바로 아래에서 시작하는 요소를 찾는다
package postgres

// findTarget finds the element a comment token (index k) annotates.
//
//   - Trailing comment (code before it on the same line): the innermost
//     element containing the last token before it (compared on the line
//     where that token ends), looking past a "," or
//     ";" that ends the line.
//   - Comment on its own line(s): the innermost element that starts at
//     the next token.
func findTarget(f *sourceFile, elems []element, k int) (element, bool) {
	prev := f.prevToken(k)
	if prev >= 0 && f.pos(int(f.tokens[prev].End)).Line == f.pos(int(f.tokens[k].Start)).Line {
		return innermost(elems, int(f.tokens[f.skipSeparatorBack(prev)].Start), false)
	}
	next := f.tokenAt(int(f.tokens[k].End))
	if next >= len(f.tokens) {
		return element{}, false
	}
	return innermost(elems, int(f.tokens[next].Start), true)
}
