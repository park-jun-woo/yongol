//ff:func feature=postgres type=parser control=sequence
//ff:what ParseQueryFile — sqlc 쿼리 파일 하나의 내용을 쿼리 목록과 진단으로 바꾼다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// ParseQueryFile parses one sqlc query file whose content is src; path is
// used for positions only. It is ParseQueryDir for a single file.
func ParseQueryFile(path string, src []byte) ([]schema.Query, []diagnostic.Diagnostic) {
	queries, diags := parseQuerySources([]source{{path: path, src: src}})
	return queries, sortDiagnostics(diags)
}
