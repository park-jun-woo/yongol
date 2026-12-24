//ff:type feature=oatg type=model
//ff:what key — 응답 do가 쓴 본문 키 하나(이름, 값 인자, TANGDOWN 위치)
package oatg

import (
	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// key is one body key a response do writes, with the argument that holds
// its value, at its name in the TANGDOWN document.
type key struct {
	Name string
	Arg  ast.DoArg
	Pos  diagnostic.Pos
}
