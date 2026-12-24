//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what levenshteinStep — 편집 거리 표의 한 열을 다음 글자로 갱신한다
package hurl

// levenshteinStep advances the distance column by the x-th rune c of the
// second string.
func levenshteinStep(column []int, s []rune, c rune, x int) {
	column[0] = x
	lastDiag := x - 1
	for y := 1; y <= len(s); y++ {
		oldDiag := column[y]
		column[y] = min(column[y]+1, column[y-1]+1, lastDiag+editCost(s[y-1], c))
		lastDiag = oldDiag
	}
}
