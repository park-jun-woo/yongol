//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what runeOffsetToByte — n번째 문자의 바이트 오프셋(넘치면 본문 길이)
package postgres

// runeOffsetToByte returns the byte offset of the n-th (0-based)
// character of text, or len(text) when text is shorter.
func runeOffsetToByte(text string, n int) int {
	i := 0
	for off := range text {
		if i == n {
			return off
		}
		i++
	}
	return len(text)
}
