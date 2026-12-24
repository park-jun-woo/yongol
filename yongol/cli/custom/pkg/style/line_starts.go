//ff:func feature=style type=util control=iteration dimension=1
//ff:what lineStarts — 원문의 줄마다 첫 바이트 오프셋(줄바꿈은 \n만)
package style

// lineStarts returns the byte offset of every line start in src. Only \n
// ends a line, as in every other SSOT of yongol.
func lineStarts(src []byte) []int {
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	return starts
}
