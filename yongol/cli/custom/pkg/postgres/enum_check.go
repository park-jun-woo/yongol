//ff:func feature=postgres type=parser control=sequence
//ff:what enumCheck — CHECK 식이 정확히 `열 IN (상수, …)`이면 열과 값 목록
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// enumCheck recognises the enum form of a CHECK expression,
// `column IN (literal, ...)`, and returns the column and the literal
// values in order. Any other expression returns "", nil.
func enumCheck(expr *pg.Node) (string, []string) {
	ae := expr.GetAExpr()
	if ae == nil || ae.Kind != pg.A_Expr_Kind_AEXPR_IN {
		return "", nil
	}
	if names := stringList(ae.Name); len(names) != 1 || names[0] != "=" {
		return "", nil
	}
	fields := ae.Lexpr.GetColumnRef().GetFields()
	if len(fields) != 1 || fields[0].GetString_() == nil {
		return "", nil
	}
	values, ok := constTexts(ae.Rexpr.GetList().GetItems())
	if !ok {
		return "", nil
	}
	return fields[0].GetString_().GetSval(), values
}
