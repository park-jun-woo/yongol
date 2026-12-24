//ff:func feature=postgres type=parser control=sequence
//ff:what addPrimaryKey — 기본키를 정하고, 이미 있으면 중복 진단한다
package postgres

import (
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// addPrimaryKey sets t's primary key to cols, or reports a second PRIMARY
// KEY at offset.
func addPrimaryKey(f *sourceFile, t *schema.Table, cols []string, offset int) {
	ctx := tangine.NewContext()
	ctx.Set("existingKey", len(t.PrimaryKey))
	ctx.Set("incomingKey", 1)
	if score, _ := policy.CheckingPGV005(ctx, nil); score > 0 {
		f.report(offset, schema.CodeDuplicatePrimaryKey, "table "+t.Name+" already has PRIMARY KEY ("+strings.Join(t.PrimaryKey, ", ")+")")
		return
	}
	t.PrimaryKey = cols
}
