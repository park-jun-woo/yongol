//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what badBrace — 문자 집합 밖의 이스케이프되지 않은 "{" 중 {n} {n,} {n,m} 꼴이 아닌 첫 위치(없으면 -1)
package hurl

// badBrace returns the index of the first unescaped "{" outside a
// character class that starts no counted repetition, or -1. Classes nest
// ("[[:alpha:]{]") and may start with a literal "]" ("[]{]"); escapes with
// braces ("\p{Greek}", "\x{41}", "\b{start}") are skipped whole.
func badBrace(pattern string) int {
	depth := 0
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case c == '\\':
			i = escapeEnd(pattern, i)
		case c == '[':
			depth++
			i = classStart(pattern, i)
		case c == ']' && depth > 0:
			depth--
		case c == '{' && depth == 0 && !countedRepetition.MatchString(pattern[i:]):
			return i
		}
	}
	return -1
}
