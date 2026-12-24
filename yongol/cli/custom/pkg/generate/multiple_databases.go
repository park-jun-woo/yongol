//ff:func feature=generate type=rule control=sequence
//ff:what multipleDatabases — PGV-006 검사와 생성 시점에 같은 DB 수 상한을 적용한다
package generate

import (
	policy "github.com/park-jun-woo/yongol/pkg/internal/schema"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func multipleDatabases(fs *yongol.Fullstack) bool {
	ctx := tangine.NewContext()
	ctx.Set("databases", len(fs.Databases))
	score, _ := policy.CheckingPGV006(ctx, nil)
	return score > 0
}
