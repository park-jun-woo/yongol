//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what sqlScan.visit — 매개변수는 번호마다 세고, 형 변환·비교·COALESCE·UPDATE·INSERT·LIMIT은 묶고, 부분 쿼리·FROM 함수·WITH 멤버는 불투명 표시
package tgmo

import (
	"maps"
	"slices"
	"testing"

	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestSqlScanVisit(t *testing.T) {
	stmt := func(sql string) *pg.Node {
		tree, err := pg.Parse(sql)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return tree.GetStmts()[0].GetStmt()
	}
	sel := stmt("SELECT $1::int8, COALESCE($2, a) FROM t WHERE b = $3 LIMIT $4").GetSelectStmt()
	targets := sel.GetTargetList()
	s := &sqlScan{Refs: map[int]int{}}
	for _, n := range []protoreflect.ProtoMessage{
		targets[0].GetResTarget().GetVal().GetTypeCast(),
		targets[1].GetResTarget().GetVal().GetCoalesceExpr(),
		sel.GetWhereClause().GetAExpr(),
		sel,
		stmt("UPDATE t SET c = $5").GetUpdateStmt(),
		stmt("INSERT INTO t (d) VALUES ($6)").GetInsertStmt(),
		targets[0].GetResTarget().GetVal().GetTypeCast().GetArg().GetParamRef(),
		targets[0].GetResTarget().GetVal().GetTypeCast().GetArg().GetParamRef(),
		sel.GetWhereClause().GetAExpr().GetRexpr().GetParamRef(),
		sel.GetFromClause()[0].GetRangeVar(),
	} {
		s.visit(n)
	}
	want := []paramUse{
		{Number: 1, Fixed: true, Kind: targetInteger}, {Number: 2, Column: "a"}, {Number: 3, Column: "b"},
		{Number: 4, Fixed: true, Kind: targetInteger}, {Number: 5, Table: "t", Column: "c"}, {Number: 6, Table: "t", Column: "d"},
	}
	if !slices.Equal(s.Uses, want) {
		t.Errorf("uses: %+v", s.Uses)
	}
	if !maps.Equal(s.Refs, map[int]int{1: 2, 3: 1}) {
		t.Errorf("refs: %v", s.Refs)
	}
	if s.Opaque {
		t.Error("plain table: opaque")
	}
	for _, n := range []protoreflect.ProtoMessage{
		stmt("SELECT * FROM (SELECT 1) x").GetSelectStmt().GetFromClause()[0].GetRangeSubselect(),
		stmt("SELECT * FROM f()").GetSelectStmt().GetFromClause()[0].GetRangeFunction(),
		stmt("WITH c AS (SELECT 1) SELECT * FROM c").GetSelectStmt().GetWithClause().GetCtes()[0].GetCommonTableExpr(),
	} {
		s := &sqlScan{Refs: map[int]int{}}
		s.visit(n)
		if !s.Opaque || s.Uses != nil || len(s.Refs) != 0 {
			t.Errorf("%T: %+v", n, s)
		}
	}
}
