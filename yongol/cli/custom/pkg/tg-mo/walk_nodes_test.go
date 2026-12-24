//ff:func feature=tgmo type=test control=sequence
//ff:what walkNodes — 뿌리부터 깊이 우선으로 모든 노드를 visit에 넘긴다(뿌리가 처음, 부분 쿼리 안 매개변수까지 빠짐없이)
package tgmo

import (
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestWalkNodes(t *testing.T) {
	tree, err := pg.Parse("SELECT $1 FROM t WHERE a IN (SELECT b FROM u WHERE c = $2) LIMIT $3")
	if err != nil {
		t.Fatal(err)
	}
	root := tree.GetStmts()[0]
	var first protoreflect.ProtoMessage
	var params []int32
	walkNodes(root.ProtoReflect(), func(n protoreflect.ProtoMessage) {
		if first == nil {
			first = n
		}
		if p, ok := n.(*pg.ParamRef); ok {
			params = append(params, p.GetNumber())
		}
	})
	if first != root {
		t.Errorf("first: %T", first)
	}
	slices.Sort(params)
	if !slices.Equal(params, []int32{1, 2, 3}) {
		t.Errorf("params: %v", params)
	}
}
