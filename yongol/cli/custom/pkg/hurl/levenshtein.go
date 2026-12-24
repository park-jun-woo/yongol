//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what levenshtein — 두 글의 편집 거리(rune 단위)
package hurl

// levenshtein is the edit distance between a and b, counted in runes.
func levenshtein(a, b string) int {
	s, t := []rune(a), []rune(b)
	column := make([]int, len(s)+1)
	for y := range column {
		column[y] = y
	}
	for x := 1; x <= len(t); x++ {
		levenshteinStep(column, s, t[x-1], x)
	}
	return column[len(s)]
}
