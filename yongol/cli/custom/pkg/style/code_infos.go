//ff:func feature=style type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 코드 전부(은퇴 포함)를 돌려준다
package style

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of style.css from codes.yaml,
// the single source of the codes: summary, legacy code, explanation,
// examples and fix, in code order (P, V, L). codes_gen.go holds the
// constants generated from it.
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
