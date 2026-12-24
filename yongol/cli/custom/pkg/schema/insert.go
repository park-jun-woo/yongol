//ff:type feature=schema type=model
//ff:what Insert — DDL 파일의 최상위 INSERT 문(원문 보존, @sentinel 여부, 충돌 무시 여부)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Insert is a top-level INSERT statement in a DDL file.
type Insert struct {
	SQL      string // statement text from INSERT through the terminating ';' (if any), verbatim
	Pos      diagnostic.Pos
	Sentinel bool // @sentinel

	// IgnoreConflicts is true when rows that conflict with existing rows
	// are skipped (PostgreSQL ON CONFLICT ... DO NOTHING).
	IgnoreConflicts bool
}
