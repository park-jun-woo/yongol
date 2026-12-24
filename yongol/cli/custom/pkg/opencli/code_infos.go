//ff:func feature=opencli type=accessor control=sequence
//ff:what CodeInfos — OpenCLI 진단 코드 목록
package opencli

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed codes.yaml
var codesYAML []byte

//go:embed GRAMMAR.md
var Grammar string

func CodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(codesYAML) }
