//ff:func feature=postgres type=parser control=selection
//ff:what applyColumnAnnotation — 열 표시(@nullable, @sensitive, @rename …)를 열 필드에 적용한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// applyColumnAnnotation sets the column field of a checked column
// annotation.
func applyColumnAnnotation(col *schema.Column, a annotation) {
	switch a.tag {
	case "nullable":
		col.Nullable = true
	case "sensitive":
		col.Sensitive = true
	case "nosensitive":
		col.NoSensitive = true
	case "archived":
		col.Archived = true
	case "rename":
		col.RenameFrom = a.args["from"]
	case "cast":
		col.CastUsing = a.args["using"]
	case "backfill":
		col.Backfill = a.args["default"]
	}
}
