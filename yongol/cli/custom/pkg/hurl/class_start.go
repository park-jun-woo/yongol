//ff:func feature=hurl type=util control=sequence
//ff:what classStart — "["(i) 뒤의 "^"와 맨 앞 "]"(글자 그대로)를 건너뛴 위치
package hurl

// classStart returns the index of the last byte of the opening of the
// class at i: "[", "[^", or with a leading literal "]" ("[]" or "[^]").
func classStart(pattern string, i int) int {
	j := i + 1
	if j < len(pattern) && pattern[j] == '^' {
		j++
	}
	if j < len(pattern) && pattern[j] == ']' {
		return j
	}
	return i
}
