//ff:func feature=openapi type=util control=sequence
//ff:what wholeParam — 경로 마디가 통째로 {이름}이면 그 이름, 아니면 마디 글자 그대로
package openapi

import "strings"

// wholeParam returns the name of a segment that is one {name} template and
// true, or the segment itself and false for a literal (a segment mixing
// text and templates, such as {name}.json, counts as a literal).
func wholeParam(seg string) (string, bool) {
	inner, ok := strings.CutPrefix(seg, "{")
	if !ok || !strings.HasSuffix(inner, "}") || strings.ContainsAny(inner[:len(inner)-1], "{}") {
		return seg, false
	}
	return inner[:len(inner)-1], true
}
