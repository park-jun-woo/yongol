//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what reportOrphanNames — 어느 문장에도 읽히지 않은 name 주석(문장 뒤, 빈 파일)을 진단한다
package postgres

import (
	"strconv"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// reportOrphanNames reports every name comment no statement read: one
// after the last statement, in a file without statements, or between a
// statement and its ";".
func reportOrphanNames(qf *queryFile) {
	for i, t := range qf.tokens {
		if !isComment(t) || qf.headers[i] || !isNameCandidate(commentLine(qf.sourceFile, t)) {
			continue
		}
		qf.report(int(t.Start), schema.CodeQueryName, "name comment "+strconv.Quote(commentLine(qf.sourceFile, t))+" is followed by no statement")
	}
}
