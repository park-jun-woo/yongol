//ff:func feature=generate type=test control=sequence
//ff:what flowRefs 시험 — 업무마다 패키지 import, flow<이름> 별칭, 함수, 트랜잭션; 업무 없는 문서는 넣지 않는다
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestFlowRefs(t *testing.T) {
	docs := []*tangdown.Document{{AST: &ast.Document{Provides: []ast.Endpoint{{Name: "GetMe"}, {Name: "DeleteMe"}}}}, {AST: &ast.Document{}}}
	flows := map[string]flowRef{}
	flowRefs(docs, "account", "m", "shop", func(_ *ast.Document, ep ast.Endpoint) bool { return ep.Name == "DeleteMe" }, flows)
	want := map[string]flowRef{
		"GetMe":    {Import: "m/internal/tangdown/shop/services/account", Alias: "flowGetMe", Func: "GetMe"},
		"DeleteMe": {Import: "m/internal/tangdown/shop/services/account", Alias: "flowDeleteMe", Func: "DeleteMe", Tx: true},
	}
	if !reflect.DeepEqual(flows, want) {
		t.Errorf("got %+v", flows)
	}
}
