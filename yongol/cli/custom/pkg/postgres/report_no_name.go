//ff:func feature=postgres type=parser control=sequence
//ff:what reportNoName — name 주석 없는 문장을 진단한다(바로 앞 쿼리가 있으면 한 이름 아래 문장 여럿으로 알린다)
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// reportNoName reports a statement sqlc would skip for want of a name
// comment. When it directly follows a query, the likely cause is a second
// statement under that query's name.
func reportNoName(qf *queryFile, start int, prev string) {
	msg := "statement has no \"-- name: <Name> :<kind>\" comment: sqlc skips it"
	if prev != "" {
		msg = "statement after query " + prev + " has no \"-- name: <Name> :<kind>\" comment: a name covers one statement, and sqlc skips this one"
	}
	qf.report(start, schema.CodeQueryNoName, msg)
}
