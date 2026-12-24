//ff:func feature=huoa type=util control=sequence
//ff:what posText — 다른 SSOT를 가리키는 메시지용 file:line:col
package huoa

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// posText writes p as file:line:col for a message that points at the
// other SSOT.
func posText(p diagnostic.Pos) string {
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}
