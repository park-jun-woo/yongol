//ff:func feature=cli type=accessor control=sequence
//ff:what cliCodeInfos — codes.yaml(yongl 명령줄 자체의 진단 코드 YGC)의 코드 전부를 돌려준다
package cli

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// cliCodeInfos returns the diagnostic codes of yongl itself (YGC): how it
// was called, not a problem of an SSOT. `yongl explain` reads them too.
func cliCodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
