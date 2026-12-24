//ff:func feature=huoa type=util control=sequence
//ff:what carriesKey — 요청이 그 operation이 선언한 API 키 헤더를 싣는지
package huoa

import "slices"

// carriesKey reports whether the request of c has a header its operation
// takes an API key from.
func carriesKey(c call) bool {
	return c.Op != nil && slices.ContainsFunc(c.Op.KeyHeaders, func(h string) bool { return hasHeader(c.Entry.Request, h) })
}
