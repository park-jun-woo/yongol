//ff:func feature=style type=util control=selection
//ff:what quoteOr — 빈 문자열이면 "(none)", 아니면 따옴표로 감싼다
package style

import "strconv"

// quoteOr quotes s for a message, or says "(none)" when s is empty.
func quoteOr(s string) string {
	switch s {
	case "":
		return "(none)"
	default:
		return strconv.Quote(s)
	}
}
