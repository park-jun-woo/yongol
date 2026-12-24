//ff:func feature=postgres type=util control=sequence
//ff:what nodeKind — pg_query 노드 종류 이름(CreateExtensionStmt 등)
package postgres

import (
	"fmt"
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// nodeKind names the concrete kind of a pg_query node, e.g.
// "CreateExtensionStmt".
func nodeKind(n *pg.Node) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", n.GetNode()), "*pg_query.Node_")
}
