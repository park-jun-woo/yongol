//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.prevToken — k번 토큰 앞의 가장 가까운 비주석 토큰 번호(없으면 -1)
package postgres

// prevToken returns the index of the nearest non-comment token before
// token k, or -1.
func (f *sourceFile) prevToken(k int) int {
	i := k - 1
	for i >= 0 && isComment(f.tokens[i]) {
		i--
	}
	return i
}
