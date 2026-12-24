//ff:func feature=stmf type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 교차 코드 전부(은퇴 포함)를 돌려준다
package stmf

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every STML ↔ Manifest cross code (STMFV-*, STMFL-*) from
// codes.yaml, the single source of the codes: summary, legacy names,
// explain text, examples, fix and basis. The constants in codes_gen.go are
// generated from the same file.
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
