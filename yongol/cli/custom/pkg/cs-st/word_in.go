//ff:func feature=csst type=util control=iteration dimension=1
//ff:what wordIn — 글에 이름이 낱말로(앞뒤 글자가 [A-Za-z0-9_-]가 아닌 곳에) 나오는지
package csst

import "strings"

// wordIn reports whether name occurs in text as a word: neither the byte
// before nor the byte after it is a letter, digit, _ or -.
func wordIn(text, name string) bool {
	for i := 0; name != ""; {
		j := strings.Index(text[i:], name)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(name)
		if (start == 0 || !classByte(text[start-1])) && (end == len(text) || !classByte(text[end])) {
			return true
		}
		i = start + 1
	}
	return false
}
