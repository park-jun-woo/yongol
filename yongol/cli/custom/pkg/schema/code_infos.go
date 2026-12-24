//ff:func feature=schema type=accessor control=sequence
//ff:what CodeInfos — codes.yaml(진단 코드 SSOT)의 DDL(PG)·Models(MO) 코드 전부(은퇴 포함)를 돌려준다
package schema

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

// CodeInfos returns every diagnostic code of the DDL (PGP, PGV) and
// Models (MOP, MOV) SSOTs from codes.yaml, the single source of the codes:
// their constants (codes_gen.go), summaries, legacy names, explanations,
// examples and fixes. Every dialect parser (pkg/postgres) reports these
// codes. The yongl CLI prints them (`yongl ddl codes`,
// `yongl models codes`, `yongl explain <CODE>`).
func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
