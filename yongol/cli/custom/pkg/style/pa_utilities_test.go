//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what paUtilities — 유틸리티의 Text·Variants·Base·Important·위치·바이트 위치를 한 줄씩 적는다
package style

import (
	"fmt"
	"strings"
)

// paUtilities formats every utility, one per line.
func paUtilities(us []Utility) string {
	var b strings.Builder
	for _, u := range us {
		fmt.Fprintf(&b, "%s %q base=%s important=%t %d:%d off=%d\n", u.Text, u.Variants, u.Base, u.Important, u.Pos.Line, u.Pos.Col, u.off)
	}
	return b.String()
}
