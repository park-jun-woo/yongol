//ff:func feature=manifest type=util control=sequence
//ff:what quote — 진단 메시지용 따옴표 문자열
package manifest

import "strconv"

// quote renders s in double quotes for a message.
func quote(s string) string {
	return strconv.Quote(s)
}
