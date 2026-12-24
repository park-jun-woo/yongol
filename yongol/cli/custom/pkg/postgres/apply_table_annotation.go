//ff:func feature=postgres type=parser control=selection
//ff:what applyTableAnnotation — 테이블 표시(@archived, @func-managed, @rename …)를 테이블 필드에 적용한다
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// applyTableAnnotation sets the table field of a checked table
// annotation.
func applyTableAnnotation(t *schema.Table, a annotation) {
	switch a.tag {
	case "archived":
		t.Archived = true
	case "func-managed":
		t.FuncManaged = true
	case "allow_destructive":
		t.AllowDestructive = true
	case "rename":
		t.RenameFrom = a.args["from"]
	case "data_migration":
		t.DataMigration = a.args["file"]
	}
}
