//ff:type feature=schema type=model
//ff:what TableRef — 쿼리 안 테이블 참조 하나(쓴 그대로의 schema·이름·별칭)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// TableRef is a table name in a query as written. Schema is "" when the
// name is not qualified (no search_path is applied), and the name may be
// a WITH member rather than a table.
type TableRef struct {
	Schema string
	Name   string
	Alias  string // "" when none
	Pos    diagnostic.Pos
}
