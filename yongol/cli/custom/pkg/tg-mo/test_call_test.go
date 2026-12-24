//ff:func feature=tgmo type=test-helper control=iteration dimension=1
//ff:what testCall — 시험용 yongol/model 호출(모델.Q, 인자 이름들, 줄 7)과 @ 매개변수 쿼리
package tgmo

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// testCall returns a call of 모델.Q at line 7, column 4 with arguments
// named args (each name at line 7, column 10) on a query Q of kind cmd
// whose parameters are @params.
func testCall(cmd schema.QueryCmd, params []string, args ...string) call {
	q := &schema.Query{Name: "Q", Cmd: cmd}
	for _, p := range params {
		q.Params = append(q.Params, schema.QueryParam{Style: schema.ParamAt, Name: p})
	}
	e := ast.Exec{Kind: ast.DoExec, Func: &ast.Ref{Alias: "모델", Name: "Q", Span: ast.Span{Line: 7, Col: 40}}, Line: 7, Col: 4}
	for _, a := range args {
		e.Args = append(e.Args, ast.DoArg{Name: a, NameSpan: ast.Span{Line: 7, Col: 10}})
	}
	return call{Exec: e, Model: true, Query: q}
}
