//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.matchParen — open번 "(" 토큰과 짝이 되는 ")" 토큰 번호(없으면 -1)
package postgres

// matchParen returns the index of the ")" token that closes the "(" at
// token open, or -1 when the input ends first.
func (f *sourceFile) matchParen(open int) int {
	depth := 0
	for i := open; i < len(f.tokens); i++ {
		depth += parenDelta(f.tokens[i])
		if depth == 0 {
			return i
		}
	}
	return -1
}
