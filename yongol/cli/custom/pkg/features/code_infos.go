//ff:func feature=features type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 코드 전부(은퇴 포함)를 돌려준다
package features

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of features.yaml and .yongol
// from codes.yaml, the single source of the codes: parse codes (FTP-*),
// the rule table's codes and the lock codes (FTV-*, FTL-*), with summary,
// legacy IDs, explanation, example and fix. codes_gen.go holds the same
// codes as constants.
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
