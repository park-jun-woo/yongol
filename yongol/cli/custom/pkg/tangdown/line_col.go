//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what lineCol — 줄의 첫 비공백 바이트 열(1부터, 바이트). 줄이 없으면 0
package tangdown

// lineCol returns the 1-based byte column of the first byte on line that is
// not a space or tab. A line out of range, or one with only blanks, gives 0.
func lineCol(src []byte, line int) int {
	if line < 1 {
		return 0
	}
	cur, col := 1, 1
	for _, c := range src {
		if cur == line && c != ' ' && c != '\t' && c != '\r' && c != '\n' {
			return col
		}
		if c == '\n' {
			cur, col = cur+1, 1
			continue
		}
		col++
	}
	return 0
}
