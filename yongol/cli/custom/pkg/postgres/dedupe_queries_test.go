//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what dedupeQueries — 이름마다 첫 쿼리만 남기고 뒤 것은 첫 위치를 들어 중복 진단하는지
package postgres

import (
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDedupeQueries(t *testing.T) {
	a1 := schema.Query{Name: "A", SQL: "SELECT 1", Pos: diagnostic.Pos{File: "a.sql", Line: 1, Col: 1}}
	b := schema.Query{Name: "B", SQL: "SELECT 2", Pos: diagnostic.Pos{File: "a.sql", Line: 3, Col: 1}}
	a2 := schema.Query{Name: "A", SQL: "SELECT 3", Pos: diagnostic.Pos{File: "b.sql", Line: 2, Col: 1}}
	a3 := schema.Query{Name: "A", SQL: "SELECT 4", Pos: diagnostic.Pos{File: "b.sql", Line: 5, Col: 1}}
	out, diags := dedupeQueries([]schema.Query{a1, b, a2, a3})
	names := []string{}
	for _, q := range out {
		names = append(names, q.Name+" "+q.SQL)
	}
	if want := []string{"A SELECT 1", "B SELECT 2"}; !slices.Equal(names, want) {
		t.Errorf("queries %q, want %q", names, want)
	}
	want := []diagnostic.Diagnostic{
		{Pos: a2.Pos, Code: schema.CodeQueryDuplicate, Message: "query A is already defined at a.sql:1:1"},
		{Pos: a3.Pos, Code: schema.CodeQueryDuplicate, Message: "query A is already defined at a.sql:1:1"},
	}
	if !equalDiags(diags, filledDiags(want)) {
		t.Errorf("diags %+v, want %+v", diags, want)
	}
	if out, diags := dedupeQueries(nil); out != nil || diags != nil {
		t.Errorf("no queries: (%v, %v)", out, diags)
	}
}
