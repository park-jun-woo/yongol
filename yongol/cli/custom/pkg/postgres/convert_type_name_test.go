//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what convertTypeName — pg_catalog 제거·별칭 해석·수정자·배열·serial NOT NULL, 그리고 SETOF·%TYPE 진단
package postgres

import (
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestConvertTypeName(t *testing.T) {
	cases := []struct {
		typ  string
		want schema.Column
	}{
		{"int", schema.Column{Type: schema.Type{Kind: schema.KindInteger, Bits: 32}, RawType: "int4"}},
		{"text", schema.Column{Type: schema.Type{Kind: schema.KindString}, RawType: "text"}},
		{"serial", schema.Column{Type: schema.Type{Kind: schema.KindInteger, Bits: 32}, RawType: "serial4", NotNull: true}},
		{"bigserial", schema.Column{Type: schema.Type{Kind: schema.KindInteger, Bits: 64}, RawType: "serial8", NotNull: true}},
		{"varchar(20)[]", schema.Column{Type: schema.Type{Kind: schema.KindString, Length: 20, ArrayDims: 1}, RawType: "varchar(20)[]"}},
		{"numeric(10,2)", schema.Column{Type: schema.Type{Kind: schema.KindDecimal, Precision: 10, Scale: 2}, RawType: "numeric(10,2)"}},
		{"timestamp with time zone", schema.Column{Type: schema.Type{Kind: schema.KindTimestamp, TimeZone: true}, RawType: "timestamptz"}},
		{"int[3][]", schema.Column{Type: schema.Type{Kind: schema.KindInteger, Bits: 32, ArrayDims: 2}, RawType: "int4[][]"}},
		{"app.mood", schema.Column{Type: schema.Type{Kind: schema.KindOther}, RawType: "app.mood"}},
	}
	for _, c := range cases {
		f, raw := testStmt(t, "CREATE TABLE t (a "+c.typ+");")
		got := convertTypeName(f, raw.Stmt.GetCreateStmt().TableElts[0].GetColumnDef().GetTypeName())
		if got != c.want || len(f.diags) != 0 {
			t.Errorf("%s: got %+v diags %v, want %+v", c.typ, got, f.diags, c.want)
		}
	}

	// SETOF and %TYPE only occur outside CREATE TABLE; build the node.
	f := newSourceFile("t.sql", "x\n  int4")
	tn := &pg.TypeName{Names: []*pg.Node{pg.MakeStrNode("pg_catalog"), pg.MakeStrNode("int4")}, Setof: true, PctType: true, Location: 4}
	if got := convertTypeName(f, tn); got.RawType != "int4" {
		t.Errorf("SETOF: RawType = %q", got.RawType)
	}
	pos := diagnostic.Pos{File: "t.sql", Line: 2, Col: 3}
	want := []diagnostic.Diagnostic{
		{Pos: pos, Code: schema.CodeUnsupportedClause, Message: "SETOF in type int4 is not supported"},
		{Pos: pos, Code: schema.CodeUnsupportedClause, Message: "%TYPE in type int4 is not supported"},
	}
	if !equalDiags(f.diags, filledDiags(want)) {
		t.Errorf("SETOF/%%TYPE diags = %+v, want %+v", f.diags, want)
	}
}
