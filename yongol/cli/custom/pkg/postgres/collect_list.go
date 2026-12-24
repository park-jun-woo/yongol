//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what collectList — 메시지 목록의 원소마다 RangeVar를 모은다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// collectList walks every message of a repeated message field.
func collectList(l protoreflect.List, out *[]*pg.RangeVar) {
	for i := 0; i < l.Len(); i++ {
		collectRangeVars(l.Get(i).Message(), out)
	}
}
