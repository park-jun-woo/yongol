//ff:func feature=tgpg type=rule control=iteration dimension=1
//ff:what TGPGV-001 — 자원 문서 주제가 어느 DB DDL에도 없는 테이블(위치: 주제 이름)
package tgpg

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/tg-pg/internal/tgpg"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgpgv001UnknownSubject finds resource documents whose subject is no
// table that the DDL of some database creates. It is reported at the
// subject name: the document wrote the name.
func tgpgv001UnknownSubject(in *input) []finding {
	var out []finding
	for _, s := range in.Subjects {
		ctx := tangine.NewContext()
		ctx.Set("definitions", len(in.Tables[s.Name]))
		if score, _ := policy.CheckingTGPGV001(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: s.Pos, Message: fmt.Sprintf("resource document subject %s is no table that the DDL of any database creates", s.Name), Advice: "Rename the document and its subject after the DDL table, or add the CREATE TABLE"})
	}
	return out
}
