//ff:type feature=postgres type=model
//ff:what element — 원문 구간과 그 구간이 만든 모델 대상(테이블·열·INSERT)
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// element is a span of source text (start..end byte offsets) together with
// the model object it produced. Annotations attach to elements by
// position. table and index locate the object without holding a pointer
// into a slice that may still grow: a column is table.Columns[index], an
// insert is table.Inserts[index].
type element struct {
	start, end int
	kind       elemKind
	table      *schema.Table
	index      int
	what       string // description for diagnostics, e.g. `column "email"`
}
