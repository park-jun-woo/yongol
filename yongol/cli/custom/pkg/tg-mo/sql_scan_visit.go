//ff:func feature=tgmo type=util control=selection
//ff:what sqlScan.visit — 노드 하나를 종류별로 본다(매개변수 수 세기, 형 변환·비교·COALESCE·UPDATE·INSERT·LIMIT 묶기, WITH·부분 쿼리·함수 표시)
package tgmo

import (
	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// visit records what node n says about the parameters: every ParamRef
// is counted, the contexts that type a parameter add uses, and a WITH
// member, subquery or function in FROM marks the scan opaque.
func (s *sqlScan) visit(n protoreflect.ProtoMessage) {
	switch x := n.(type) {
	case *pg.ParamRef:
		s.Refs[int(x.Number)]++
	case *pg.TypeCast:
		s.scanTypeCast(x)
	case *pg.A_Expr:
		s.scanAExpr(x)
	case *pg.CoalesceExpr:
		s.scanCoalesce(x)
	case *pg.UpdateStmt:
		s.scanTargets(x.Relation, x.TargetList)
	case *pg.InsertStmt:
		s.scanInsert(x)
	case *pg.SelectStmt:
		s.scanLimit(x)
	case *pg.RangeSubselect, *pg.RangeFunction, *pg.CommonTableExpr:
		s.Opaque = true
	}
}
