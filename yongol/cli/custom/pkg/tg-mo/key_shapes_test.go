//ff:func feature=tgmo type=test control=sequence
//ff:what keyShapes — 키마다 결과 키 합집합과 쿼리 이름, 모르는 쓰기가 하나라도 있으면 Opaque
package tgmo

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestKeyShapes(t *testing.T) {
	one := func(name string, cols ...string) *schema.Query {
		q := &schema.Query{Name: name, Cmd: schema.CmdOne}
		for _, c := range cols {
			q.Stmt.Columns = append(q.Stmt.Columns, schema.ResultColumn{Column: c})
		}
		return q
	}
	out := func(key string) ast.Exec { return ast.Exec{Outputs: []ast.DoOutput{{Key: key, Name: "result"}}} }
	d := document{Calls: []call{
		{Exec: out("a"), Model: true, Query: one("A", "id", "x")},
		{Exec: out("a"), Model: true, Query: one("B", "id", "y")},
		{Exec: out("b"), Model: true, Query: one("C", "id", "z")},
		{Exec: out("b")},
	}}
	got := keyShapes(d)
	if a := got["a"]; a.Opaque || !slices.Equal(sortedKeys(a.Keys), []string{"id", "x", "y"}) || !slices.Equal(a.Queries, []string{"A", "B"}) {
		t.Errorf("a: %+v", a)
	}
	if b := got["b"]; !b.Opaque {
		t.Errorf("b: %+v", b)
	}
}
