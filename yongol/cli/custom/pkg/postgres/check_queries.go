//ff:func feature=postgres type=rule control=iteration dimension=1
//ff:what checkQueries — 쿼리마다 WHERE 없는 UPDATE·DELETE(MOV-002)·이름 PascalCase(MOV-003)·:exec 반환(MOV-004)·위치 매개변수(MOV-006)·:many LIMIT(MOL-001)를 검사한다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkQueries runs the checks of one query on every query.
func checkQueries(queries []schema.Query) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, q := range queries {
		diags = append(diags, checkQueryWhere(q)...)
		diags = append(diags, checkQueryNameCase(q)...)
		diags = append(diags, checkQueryExecRows(q)...)
		diags = append(diags, checkQueryPositional(q)...)
		diags = append(diags, checkQueryLimit(q)...)
	}
	return diags
}
