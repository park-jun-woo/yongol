//ff:func feature=tgmo type=util control=selection
//ff:what queryResultKind — model do가 쿼리 결과로 맥락 키(하위 키 sub)에 쓰는 값 꼴(:many 목록, :execrows 정수, :one 행·열 하나)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// queryResultKind returns the value kind the generated model do writes
// as the result of q, or under its key sub when sub is not "": a :many
// result is a list, an :execrows result an integer, a :one result with
// one non-star column that column's value and any other :one result a
// row (an object), whose fields are resultSubKind. Everything else is
// valueUnknown.
func queryResultKind(q *schema.Query, tables []schema.Table, sub string) valueKind {
	cols := q.Stmt.Columns
	single := len(cols) == 1 && !cols[0].Star
	switch {
	case sub != "" && q.Cmd == schema.CmdOne && !single:
		return resultSubKind(q, tables, sub)
	case sub != "":
		return valueUnknown
	case q.Cmd == schema.CmdMany:
		return valueArray
	case q.Cmd == schema.CmdExecRows:
		return valueInteger
	case q.Cmd == schema.CmdOne && single:
		return resultColumnValue(q, tables, cols[0], queryOpaque(q))
	case q.Cmd == schema.CmdOne:
		return valueObject
	default:
		return valueUnknown
	}
}
