//ff:func feature=ftoa type=util control=sequence
//ff:what posText — 메시지에 넣을 위치 "파일:줄:열"
package ftoa

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// posText writes p as file:line:col for a message that points at the
// other SSOT.
func posText(p diagnostic.Pos) string {
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}
