//ff:func feature=stoa type=util control=sequence
//ff:what typeText — 진단 문구에 쓰는 형 글자(형 이름을 |로, 배열 항목, null)
package stoa

import "strings"

// typeText writes t for a message: "string", "integer|null", "array of
// string", "null".
func typeText(t *vtype) string {
	if t.Null {
		return "null"
	}
	s := strings.Join(t.Kinds, "|")
	if t.Item != nil {
		s += " of " + typeText(t.Item)
	}
	if t.Nullable {
		s += "|null"
	}
	return s
}
