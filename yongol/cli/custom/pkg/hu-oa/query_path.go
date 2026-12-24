//ff:func feature=huoa type=util control=sequence
//ff:what queryPath — jsonpath 질의의 경로 글자(자리표시자가 있거나 글자 인자가 아니면 거짓)
package huoa

import "github.com/park-jun-woo/yongol/pkg/hurl"

// queryPath returns the path text of the jsonpath query q: its first
// argument when it is a string without placeholders.
func queryPath(q hurl.Query) (string, bool) {
	if len(q.Args) == 0 || q.Args[0].Kind != hurl.KindString || q.Args[0].Template == nil {
		return "", false
	}
	return templateText(*q.Args[0].Template)
}
