//ff:type feature=oatg type=model
//ff:what boundExec — op에 묶인 업무의 do 문 하나(문서, op, 문, 호출 함수의 패키지 경로)
package oatg

import (
	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// boundExec is one do statement of the endpoint of an operation document,
// with the import path of the package its function alias names ("" when
// the alias is not declared in tangdown:참조).
type boundExec struct {
	Doc     *tangdown.Document
	Op      *operation
	Exec    ast.Exec
	Package string
}
