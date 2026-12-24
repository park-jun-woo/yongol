//ff:type feature=schema type=model
//ff:what ResultColumn — SELECT 목록·RETURNING 항목 하나(식 원문·별칭·*·sqlc.embed)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// ResultColumn is one item of a SELECT list or RETURNING list.
type ResultColumn struct {
	Expr   string // the expression as written, alias excluded (`sqlc.embed(t)` for an embed)
	Alias  string // AS name; "" when none
	Star   bool   // `*`, `t.*` or sqlc.embed(t)
	Embed  bool   // sqlc.embed(t)
	Table  string // qualifier of `t.*` / `t.col`, or the embedded table
	Column string // column name when Expr is a plain column reference (`col`, `t.col`)
	Pos    diagnostic.Pos
}
