//ff:func feature=postgres type=parser control=sequence
//ff:what finalizeTable — 합친 테이블 하나의 열 중복·기본키 NOT NULL·키가 가리키는 열·열 NULL 여부·민감한 이름·INSERT(@sentinel)를 확인한다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// finalizeTable runs the checks that need the whole merged table:
// duplicate columns, primary key columns (made NOT NULL), the columns
// named by foreign keys, indexes and enum CHECKs, then every column's
// NULL decision (after the primary key is marked), sensitive-looking
// column names and the INSERTs (sentinel rows only).
func finalizeTable(t *schema.Table) []diagnostic.Diagnostic {
	diags := duplicateColumns(t)
	diags = append(diags, markPrimaryKey(t)...)
	diags = append(diags, checkKeyColumns(t)...)
	diags = append(diags, checkColumnNullability(t)...)
	diags = append(diags, checkSensitiveNames(t)...)
	return append(diags, checkInserts(t)...)
}
