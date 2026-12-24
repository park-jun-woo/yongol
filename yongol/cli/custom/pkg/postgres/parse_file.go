//ff:func feature=postgres type=parser control=sequence
//ff:what ParseFile — DDL 파일 하나의 내용을 테이블 목록과 진단으로 바꾼다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseFile parses one PostgreSQL DDL file whose content is src; path is
// used for positions only. It is ParseDir for a single file.
func ParseFile(path string, src []byte) ([]schema.Table, []diagnostic.Diagnostic) {
	tables, diags := parseSources([]source{{path: path, src: src}})
	return tables, sortDiagnostics(diags)
}
