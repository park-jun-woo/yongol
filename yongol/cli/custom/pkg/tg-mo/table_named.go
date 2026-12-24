//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what tableNamed — DB의 DDL 테이블 중 쿼리에 쓴 이름(스키마 없으면 public)의 것, 없으면 nil
package tgmo

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// tableNamed returns the table of tables a query names schemaName.name
// (case folded; no schema means public), or nil.
func tableNamed(tables []schema.Table, schemaName, name string) *schema.Table {
	if schemaName == "" {
		schemaName = "public"
	}
	for i := range tables {
		if tables[i].Name == strings.ToLower(name) && tables[i].Schema == strings.ToLower(schemaName) {
			return &tables[i]
		}
	}
	return nil
}
