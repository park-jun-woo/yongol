//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what missingColumns — 이름 목록 중 테이블에 없는 열마다 진단을 만든다
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// missingColumns reports each of names that is not a column of t, at pos;
// what names the referring construct.
func missingColumns(t *schema.Table, names []string, pos diagnostic.Pos, what string) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, n := range names {
		ctx := tangine.NewContext()
		ctx.Set("columnFound", t.Column(n) != nil)
		if score, _ := policy.CheckingPGV002(ctx, nil); score > 0 {
			diags = append(diags, newDiagnostic(pos, schema.CodeUnknownColumn, what+" column "+n+" is not a column of table "+t.Name))
		}
	}
	return diags
}
