//ff:func feature=generate type=util control=iteration dimension=2
//ff:what flowRefs — 한 TANGDOWN 패키지 문서들의 업무마다 다리가 부를 생성 함수 자리(app 패키지 import, 별칭, 함수, 트랜잭션)를 flows에 넣는다
package generate

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangcore/go/pkg/gen"
)

// flowRefs adds to flows, keyed by Go function name, every endpoint of the
// documents of the TANGDOWN package at <app>/services/<dir> (app: the app's Go
// package name): the import path of that package's generated Go package,
// an alias flow<Name> for the bridge file, the function and whether it
// runs in a transaction (tx).
func flowRefs(docs []*tangdown.Document, dir, module, app string, tx func(*ast.Document, ast.Endpoint) bool, flows map[string]flowRef) {
	for _, d := range docs {
		for _, ep := range d.AST.Provides {
			name := gen.GoIdentExported(ep.Name)
			flows[name] = flowRef{Import: flowImport(module, app, dir), Alias: "flow" + name, Func: name, Tx: tx(d.AST, ep)}
		}
	}
}
