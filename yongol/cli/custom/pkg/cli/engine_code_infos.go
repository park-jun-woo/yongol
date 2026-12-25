//ff:func feature=cli type=accessor control=sequence
//ff:what engineCodeInfos — engine_codes.yaml(TANGDOWN 엔진이 내는 코드 중 explain이 설명하는 것)의 코드 전부를 돌려준다
package cli

import (
	_ "embed"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

//go:embed engine_codes.yaml
var engineCodesYAML []byte

// engineCodeInfos returns the TANGDOWN engine codes that `yongl explain`
// knows. The engine module exports its codes without their explanations.
func engineCodeInfos() []diagnostic.CodeInfo { return diagnostic.MustParseCodes(engineCodesYAML) }
