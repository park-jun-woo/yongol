//ff:func feature=huoa type=util control=sequence
//ff:what expectedClass — 요청이 기대하는 상태의 백의 자리(2xx면 2), 응답 줄이 없거나 HTTP *이면 0
package huoa

// expectedClass returns the hundreds digit of the status c expects (2 for
// a 2xx), or 0 when c has no response line or expects HTTP *.
func expectedClass(c call) int {
	r := c.Entry.Response
	if r == nil || r.StatusAny {
		return 0
	}
	return r.Status / 100
}
