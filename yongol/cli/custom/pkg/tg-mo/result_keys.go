//ff:func feature=tgmo type=util control=selection
//ff:what resultKeys — 모델 쿼리 결과를 맥락에 쓴 값의 키 집합(:many는 목록이라 빈 집합, :one은 열 키, 그 밖은 모름)
package tgmo

import "github.com/park-jun-woo/yongol/pkg/schema"

// resultKeys returns the keys of the value the generated model do writes
// as the result of q: a :many result is a list and has none, a :one
// result has its columnKeys. ok is false for other query kinds.
func resultKeys(q *schema.Query) (map[string]bool, bool) {
	switch q.Cmd {
	case schema.CmdMany:
		return map[string]bool{}, true
	case schema.CmdOne:
		return columnKeys(q.Stmt.Columns)
	default:
		return nil, false
	}
}
