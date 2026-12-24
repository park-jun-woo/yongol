//ff:type feature=tangdown type=model
//ff:what OpExec — 업무가 닿는 do 문장 하나와 그 문서, 함수 별칭이 가리키는 참조 경로
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// OpExec is one do statement an endpoint reaches: the statement, the
// document it is written in and the reference path of its function alias
// ("" for a function of the same package).
type OpExec struct {
	Doc     *Document
	Exec    ast.Exec
	Package string
}
