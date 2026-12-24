//go:build ignore

// 지울 파일: tangdown 오류 문자열("path:line: message")을 자르지 않고 diag.FromError로 코드·줄·열을 받는다(2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=sequence
//ff:what Document.splitLocated — "path:line: message"에서 줄과 문구를 떼어 낸다(줄 없으면 0)
package tangdown

import (
	"strconv"
	"strings"
)

// splitLocated splits a tangdown diagnostic "path:line: message" (or
// "path: message") of d into its line and message. A text without d's
// path prefix is kept whole with line 0.
func (d *Document) splitLocated(text string) (int, string) {
	rest, ok := strings.CutPrefix(text, d.Path+":")
	if !ok {
		return 0, text
	}
	num, msg, found := strings.Cut(rest, ":")
	line, err := strconv.Atoi(num)
	if !found || err != nil {
		return 0, strings.TrimSpace(rest)
	}
	return line, strings.TrimSpace(msg)
}
