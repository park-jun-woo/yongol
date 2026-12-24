//ff:func feature=hurl type=util control=iteration dimension=1
//ff:what literalText — 자리표시자 없는 템플릿의 글자. 자리표시자가 있으면 거짓
package hurl

import "strings"

// literalText returns the text of t when it holds no placeholder.
func literalText(t Template) (string, bool) {
	var b strings.Builder
	for _, p := range t.Parts {
		if p.Placeholder != nil {
			return "", false
		}
		b.WriteString(p.Text)
	}
	return b.String(), true
}
