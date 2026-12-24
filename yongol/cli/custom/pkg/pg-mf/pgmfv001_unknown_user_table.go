//ff:func feature=pgmf type=rule control=sequence
//ff:what PGMFV-001 — backend.auth.user_table이 어느 DB의 DDL 테이블도 아님(위치: user_table 키)
package pgmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/pg-mf/internal/pgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// pgmfv001UnknownUserTable finds a backend.auth.user_table that no
// database's DDL creates.
func pgmfv001UnknownUserTable(in *input) []finding {
	name := in.Auth.UserTable
	ctx := tangine.NewContext()
	ctx.Set("userTable", name)
	ctx.Set("tableFound", len(in.UserTables) > 0)
	if score, _ := policy.CheckingPGMFV001(ctx, nil); score <= 0 {
		return nil
	}
	return []finding{{Pos: in.Source.At("backend.auth.user_table"), Message: fmt.Sprintf("backend.auth.user_table %q is no table of any database", name), Advice: "Name the table the claims come from as its DDL writes it, or add its CREATE TABLE under specs/dbs/<DB>/"}}
}
