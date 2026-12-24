//ff:func feature=style type=util control=iteration dimension=1
//ff:what valueText — 토큰 열을 값 문자열로(주석은 빼고 토큰 사이 공백은 한 칸으로, 문자열 안은 그대로, 앞뒤 공백 없음)
package style

import "strings"

// valueText joins toks into a value: comments dropped, every run of
// whitespace between tokens collapsed to one space, no leading or trailing
// space. Whitespace inside a string token is kept as written.
func valueText(toks []tok) string {
	var b strings.Builder
	for _, t := range toks {
		s := tokText(t)
		if s == " " && (b.Len() == 0 || strings.HasSuffix(b.String(), " ")) {
			continue
		}
		b.WriteString(s)
	}
	return strings.TrimSuffix(b.String(), " ")
}
