//ff:func feature=oapg type=util control=iteration dimension=2
//ff:what tableSchemas — app 이름 순·스키마 이름 순으로 테이블을 가리키는 components.schemas 스키마를 모은다($ref 스키마는 넘긴다)
package oapg

import "strings"

// tableSchemas returns, app by app and name by name, every inline
// components.schemas schema whose name names a DDL table (tableName),
// with the tables of that name. A schema written as a $ref is skipped.
// With views, also pair a FooView projection with foos for shared column
// constraints. An exact table match always wins.
func tableSchemas(in *input, views bool) []tableSchema {
	var out []tableSchema
	for _, app := range sortedKeys(in.APIs) {
		doc := in.APIs[app]
		if doc == nil || doc.T == nil || doc.T.Components == nil {
			continue
		}
		for _, name := range sortedKeys(doc.T.Components.Schemas) {
			ref := doc.T.Components.Schemas[name]
			tables := in.Tables[tableName(name)]
			if views && len(tables) == 0 && strings.HasSuffix(name, "View") {
				tables = in.Tables[tableName(strings.TrimSuffix(name, "View"))]
			}
			if ref != nil && ref.Ref == "" && ref.Value != nil && len(tables) > 0 {
				out = append(out, tableSchema{Doc: doc, Name: name, Schema: ref.Value, Tables: tables})
			}
		}
	}
	return out
}
