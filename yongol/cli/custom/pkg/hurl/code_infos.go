//ff:func feature=hurl type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 코드 전부(은퇴 포함)를 돌려준다
package hurl

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of Hurl from codes.yaml, the
// single source of the codes: summary, legacy name, explanation, example
// and fix, in code order (retired codes included). codes_gen.go holds the
// constants generated from it. The yongl CLI reads it for
// "yongl hurl codes" and "yongl explain".
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
