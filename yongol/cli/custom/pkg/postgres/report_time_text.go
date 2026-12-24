//ff:func feature=postgres type=rule control=iteration dimension=2
//ff:what reportTimeText — 쿼리가 시각 값을 글자로 바꿔 열에 써 넣으면 캐스트 위치에 진단한다(MOV-005)
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// reportTimeText reports every cast of a time value to a character type
// in the values query name's statement writes (writtenValues), at the
// cast.
func reportTimeText(qf *queryFile, name string, stmt *pg.Node) {
	for _, v := range writtenValues(stmt) {
		var casts []*pg.TypeCast
		collectTimeText(v.ProtoReflect(), &casts)
		for _, tc := range casts {
			qf.report(int(tc.GetLocation()), schema.CodeQueryTimeText, "query "+name+": writes a time value cast to text; store it in a time column (TIMESTAMPTZ, DATE) and write it without the cast")
		}
	}
}
