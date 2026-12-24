//ff:func feature=postgres type=rule control=sequence
//ff:what checkQueryNameCase — 쿼리 이름이 PascalCase(A-Z로 시작, "_" 없음)가 아니면 진단한다(MOV-003)
package postgres

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkQueryNameCase reports q when its name (a Go identifier, MOP-004)
// does not start with an upper-case letter A-Z or holds "_".
func checkQueryNameCase(q schema.Query) []diagnostic.Diagnostic {
	ctx := tangine.NewContext()
	ctx.Set("name", q.Name)
	if score, _ := policy.CheckingMOV003(ctx, nil); score <= 0 {
		return nil
	}
	return []diagnostic.Diagnostic{newDiagnostic(q.Pos, schema.CodeQueryNameCase, "query name "+q.Name+" is not PascalCase (an upper-case letter first, no \"_\")")}
}
