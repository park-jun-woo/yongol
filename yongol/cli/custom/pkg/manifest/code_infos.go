//ff:func feature=manifest type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 코드 전부(은퇴 포함)를 돌려준다
package manifest

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of manifest.yaml from codes.yaml,
// the single source of the codes: parse codes (MFP), check rules (MFV) and
// lint rules (MFL), in code order, with summary, legacy code, explanation,
// example and fix. `yongl manifest codes` and `yongl explain` read it.
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
