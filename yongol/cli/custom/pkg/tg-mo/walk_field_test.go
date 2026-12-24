//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what walkField — 메시지 필드는 그 아래를, 목록 필드는 항목마다 훑고, 스칼라 필드는 아무것도 넘기지 않음
package tgmo

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestWalkField(t *testing.T) {
	tree, err := pg.Parse("SELECT $1, $2 FROM t WHERE a = $3")
	if err != nil {
		t.Fatal(err)
	}
	sel := tree.GetStmts()[0].GetStmt().GetSelectStmt()
	m := sel.ProtoReflect()
	ref := sel.GetWhereClause().GetAExpr().GetRexpr().GetParamRef().ProtoReflect()
	for _, c := range []struct {
		m     protoreflect.Message
		field protoreflect.Name
		want  int
	}{
		{m, "target_list", 2},
		{m, "where_clause", 1},
		{ref, "number", 0},
		{ref, "location", 0},
	} {
		fd := c.m.Descriptor().Fields().ByName(c.field)
		if fd == nil {
			t.Fatalf("no field %s", c.field)
		}
		params := 0
		walkField(fd, c.m.Get(fd), func(n protoreflect.ProtoMessage) {
			if _, ok := n.(*pg.ParamRef); ok {
				params++
			}
		})
		if params != c.want {
			t.Errorf("%s: %d params", c.field, params)
		}
	}
}
