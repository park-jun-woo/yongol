//ff:func feature=hurl type=util control=sequence
//ff:what quoteText — 진단 메시지에 넣을 글을 Go 따옴표 꼴로
package hurl

import "strconv"

// quoteText quotes text for a diagnostic message.
func quoteText(text string) string {
	return strconv.Quote(text)
}
