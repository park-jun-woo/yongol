//ff:func feature=pgmf type=rule control=iteration dimension=1
//ff:what PGMFV-003 — 클레임 타입이 그 user_table 열 타입과 맞지 않음(위치: 그 클레임 필드)
package pgmf

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/pg-mf/internal/pgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// pgmfv003ClaimColumnType finds claims whose type does not fit the type of
// their user_table column (claimTypeFits). Claims without a column
// (PGMFV-002) or with a type outside the claim types (MFV) are not judged.
func pgmfv003ClaimColumnType(in *input) []finding {
	var out []finding
	for _, field := range sortedKeys(in.Auth.Claims) {
		c := in.Auth.Claims[field]
		tables := in.UserTables
		kind := "user_table"
		if c.Key == "sid" && hasColumn(in.Tables["user_sessions"], "id") {
			tables = in.Tables["user_sessions"]
			kind = "table"
			c.Key = "id"
		}
		col, types := claimColumn(tables, c.Key)
		ctx := tangine.NewContext()
		ctx.Set("claimType", c.Type)
		ctx.Set("columnTypes", types)
		ctx.Set("columnCount", len(types))
		if score, _ := policy.CheckingPGMFV003(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, finding{Pos: in.Source.At("backend.auth.claims." + field), Message: fmt.Sprintf("claim %s is %s:%s but column %s of %s %s is %s", field, in.Auth.Claims[field].Key, c.Type, col.Name, kind, tables[0].Name, col.RawType), Advice: fmt.Sprintf("Declare the claim with the type of the column (%s), or change the column type", claimTypeFor(col))})
	}
	return out
}
