//ff:func feature=postgres type=util control=selection
//ff:what isTimeValue — 식이 현재 시각(NOW() 등 함수, CURRENT_TIMESTAMP 등 값 함수, 시각 타입으로의 캐스트)인지 본다
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// isTimeValue reports whether n is the current time: a time function
// (NOW(), ...), a time SQL value function (CURRENT_TIMESTAMP, ...), or
// such a value cast to a time type.
func isTimeValue(n *pg.Node) bool {
	switch v := n.GetNode().(type) {
	case *pg.Node_TypeCast:
		return timeCastTypes[lastName(v.TypeCast.GetTypeName().GetNames())] && isTimeValue(v.TypeCast.GetArg())
	case *pg.Node_SqlvalueFunction:
		return timeValueOps[v.SqlvalueFunction.GetOp()]
	case *pg.Node_FuncCall:
		return timeFuncs[lastName(v.FuncCall.GetFuncname())]
	}
	return false
}
