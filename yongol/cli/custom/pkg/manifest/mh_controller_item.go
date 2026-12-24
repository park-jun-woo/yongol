//ff:func feature=manifest type=helper control=sequence
//ff:what mhControllerItem — backend.controller 목록에서 거절한 항목 하나의 발견(모르는 이름 또는 중복)
package manifest

import (
	"slices"
	"strconv"
	"strings"
)

// mhControllerItem is the finding for item i, name, of a
// backend.controller list that MFV-075 rejects: unknown, or listed before.
func mhControllerItem(i int, name string) Finding {
	msg := "backend.controller lists " + quote(name) + " twice"
	if kinds := contractKinds(); !slices.Contains(kinds, name) {
		msg = "backend.controller lists " + quote(name) + ", which is not one of " + strings.Join(kinds, ", ")
	}
	return Finding{Path: "backend.controller[" + strconv.Itoa(i) + "]", Message: msg}
}
