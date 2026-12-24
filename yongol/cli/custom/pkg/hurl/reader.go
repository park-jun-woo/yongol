//ff:type feature=hurl type=parser
//ff:what reader — 글자(rune) 단위 커서와 글자별 위치 표, 무시된 입력 진단 모음
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// reader walks a text rune by rune, as the Reader of hurl_core does. idx is
// the cursor (a rune index); saving and restoring idx is how the parser
// backtracks. line and col give the position of every rune index (len(buf)
// included, the end of the text); col counts bytes.
//
// ignored collects the HUP-003 diagnostics: text Hurl 6.0.0
// reads past without using. Sub-readers (placeholder expressions, cookie
// paths) share the slice of their parent.
type reader struct {
	file    string
	buf     []rune
	line    []int
	col     []int
	idx     int
	ignored *[]diagnostic.Diagnostic
}
