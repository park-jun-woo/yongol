//ff:func feature=hurl type=util control=sequence
//ff:what isFilenameChar — 이스케이프 없이 파일 이름에 쓸 수 있는 글자인지(# ; { } 공백 줄바꿈 \ 제외)
package hurl

import "strings"

// isFilenameChar reports whether c may appear unescaped in a file name.
func isFilenameChar(c rune) bool {
	return !strings.ContainsRune("#;{} \n\\", c)
}
