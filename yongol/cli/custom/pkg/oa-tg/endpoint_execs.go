//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what endpointExecs — 업무 하나의 do 문(함수가 있는 것)을 op와 함수 패키지 경로에 묶는다(op가 nil이면 없음)
package oatg

import (
	"github.com/tangine/tangcore/go/pkg/ast"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// endpointExecs binds the do statements of execs that call a function to
// op, resolving each function alias through the tangdown:참조 lines of d.
// A nil op (the endpoint names no operation) gives none.
func endpointExecs(d *tangdown.Document, op *operation, execs []ast.Exec) []boundExec {
	if op == nil {
		return nil
	}
	var out []boundExec
	for _, e := range execs {
		if e.Kind != ast.DoExec || e.Func == nil {
			continue
		}
		out = append(out, boundExec{Doc: d, Op: op, Exec: e, Package: seePackage(d.AST, e.Func.Alias)})
	}
	return out
}
