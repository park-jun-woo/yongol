//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=util control=sequence
//ff:what goImportName — tangdown gen이 참조 별칭을 import하는 Go 이름(키워드·미리 선언된 이름이면 +pkg)
package generate

import (
	"go/token"
	"go/types"

	"github.com/tangine/tangcore/go/pkg/gen"
)

// goImportName is the name tangdown gen imports a See alias under (tangdown's
// unexported goImportName): the alias itself, or its Go identifier + "pkg"
// when that identifier is a Go keyword or predeclared (`error` → errorpkg).
func goImportName(alias string) string {
	id := gen.GoIdent(alias)
	if token.IsKeyword(id) || types.Universe.Lookup(id) != nil {
		return id + "pkg"
	}
	return alias
}
