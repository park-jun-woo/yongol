//ff:func feature=tgmo type=rule control=sequence
//ff:what stateGuard — WHERE의 필수 조건인 상태 열 = 상수 또는 IN 목록만 본다
package tgmo

import pg "github.com/pganalyze/pg_query_go/v6"

// Only AND preserves the necessity of each child. Do not descend into
// OR, NOT, a subquery or a comparison on a different column.
func stateGuard(n *pg.Node, table, col, to string, keys map[string]bool) bool {
	if b := n.GetBoolExpr(); b != nil && b.GetBoolop() == pg.BoolExprType_AND_EXPR {
		for _, arg := range b.GetArgs() {
			if stateGuard(arg, table, col, to, keys) {
				return true
			}
		}
		return false
	}
	x := n.GetAExpr()
	fields := x.GetLexpr().GetColumnRef().GetFields()
	if len(fields) != 1 || kebabName(fields[0].GetString_().GetSval()) != col {
		return false
	}
	if len(x.GetName()) != 1 || x.GetName()[0].GetString_().GetSval() != "=" {
		return false
	}
	vals := []*pg.Node{x.GetRexpr()}
	if x.GetKind() == pg.A_Expr_Kind_AEXPR_IN {
		vals = x.GetRexpr().GetList().GetItems()
	} else if x.GetKind() != pg.A_Expr_Kind_AEXPR_OP {
		return false
	}
	for _, v := range vals {
		from := v.GetAConst().GetSval().GetSval()
		if from == "" || !keys[transitionKey(table, from+" → "+to)] {
			return false
		}
	}
	return len(vals) > 0
}
