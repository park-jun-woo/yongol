//ff:func feature=tgmo type=util control=selection
//ff:what writesColumn — 구문 노드가 UPDATE 테이블 SET 열 또는 INSERT INTO 테이블 … ON CONFLICT DO UPDATE SET 열인가
package tgmo

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// writesColumn reports whether node n moves column col (kebab-case) of
// existing rows of table: an UPDATE of table assigning it, or an INSERT
// into table whose ON CONFLICT DO UPDATE assigns it.
func writesColumn(n protoreflect.ProtoMessage, table, col string) bool {
	switch x := n.(type) {
	case *pg.UpdateStmt:
		return strings.EqualFold(x.GetRelation().GetRelname(), table) && targetsColumn(x.GetTargetList(), col)
	case *pg.InsertStmt:
		return strings.EqualFold(x.GetRelation().GetRelname(), table) && targetsColumn(x.GetOnConflictClause().GetTargetList(), col)
	}
	return false
}
