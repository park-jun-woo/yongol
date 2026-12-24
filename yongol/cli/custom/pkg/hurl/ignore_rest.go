//ff:func feature=hurl type=parser control=sequence
//ff:what ignoreRest — reader에 남은 글(앞뒤 공백 제외 후 비어 있지 않으면)을 무시된 입력으로 진단
package hurl

import "strings"

// ignoreRest reports the unread rest of a sub-reader, unless it is only
// spaces (trailing spaces are not content).
func ignoreRest(r *reader, where string) {
	rest := string(r.buf[r.idx:])
	if strings.TrimSpace(rest) == "" {
		return
	}
	r.ignore(r.here(), "Hurl 6.0.0 ignores "+quoteText(rest)+" "+where)
}
