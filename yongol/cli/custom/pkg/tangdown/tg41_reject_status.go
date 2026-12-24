//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-041 — 거절의 code 글자값이 등록된 4xx·5xx HTTP 상태가 아니다
package tangdown

import (
	"fmt"
	"net/http"
	"strconv"
)

// tg41RejectStatus finds rejections whose integer code literal is not a
// registered client or server error status (net/http StatusText, 400 to
// 599): the generated failure() turns a code outside 400..599 into 500,
// and an unregistered one inside reaches the client unknown (legacy
// S-58). A code from 맥락 and a code that is no integer (YGV-040) are
// not checked.
func tg41RejectStatus(d *Document) []finding {
	var out []finding
	for _, e := range d.execs() {
		n, err := strconv.Atoi(rejectStatus(e))
		if !d.isReject(e) || err != nil || n >= 400 && n <= 599 && http.StatusText(n) != "" {
			continue
		}
		a, _ := execArg(e, rejectCode)
		msg := fmt.Sprintf("rejection code %d is not a 4xx or 5xx status: the generated handler answers 500 instead", n)
		if n >= 400 && n <= 599 {
			msg = fmt.Sprintf("rejection code %d is not a registered HTTP status", n)
		}
		out = append(out, finding{At: orLine(a.ValueSpan, e.Line), Message: msg, Advice: "Use a registered 4xx status for a client error (400, 401, 403, 404, 409, 422 …) and 5xx for a server error"})
	}
	return out
}
