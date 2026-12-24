//ff:func feature=features type=util control=selection
//ff:what posRef — 먼저 나온 자리를 문구로: 같은 파일이면 "line N", 다른 파일이면 "파일:N"
package features

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// posRef names the position first for a message reported at at: its line
// when both are in one file, file:line when the catalog is a folder and
// first is in another file.
func posRef(first, at diagnostic.Pos) string {
	switch {
	case first.File == at.File:
		return fmt.Sprintf("line %d", first.Line)
	default:
		return fmt.Sprintf("%s:%d", first.File, first.Line)
	}
}
