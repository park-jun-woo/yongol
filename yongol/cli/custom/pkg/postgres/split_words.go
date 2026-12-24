//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what splitWords — 문자열을 공백으로 나눠 낱말마다 파일 오프셋을 붙인다
package postgres

import (
	"strings"
	"unicode"
)

// splitWords splits s at white space; base is the file offset of s[0].
func splitWords(s string, base int) []word {
	var out []word
	rest, off := s, base
	for {
		trimmed := strings.TrimLeftFunc(rest, unicode.IsSpace)
		off += len(rest) - len(trimmed)
		if trimmed == "" {
			return out
		}
		n := strings.IndexFunc(trimmed, unicode.IsSpace)
		if n < 0 {
			n = len(trimmed)
		}
		out = append(out, word{text: trimmed[:n], offset: off})
		rest, off = trimmed[n:], off+n
	}
}
