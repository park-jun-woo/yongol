//ff:type feature=hurl type=parser
//ff:what encChar — 템플릿 글자 하나(해석한 값, 원문, 위치)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// encChar is one character of a template before placeholders are found:
// the decoded rune c, its source text s (an escape sequence or the rune
// itself) and the position of s.
type encChar struct {
	c   rune
	s   string
	pos diagnostic.Pos
}
