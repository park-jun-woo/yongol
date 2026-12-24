//ff:func feature=tangdown type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 코드 전부(엔진 TGP·TGV·TGL과 프로파일 YG*)를 돌려준다
package tangdown

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of the TANGDOWN documents from
// codes.yaml, the single source of the codes: the wrapped engine codes
// TGP, TGV, TGL, then the profile codes YGP-*, YGV-* in code order, with
// their summaries, legacy codes and explain text.
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
