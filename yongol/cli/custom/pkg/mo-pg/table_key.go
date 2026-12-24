//ff:func feature=mopg type=util control=sequence
//ff:what tableKey — DDL 테이블의 "schema.이름" 키(schema가 비면 public)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// tableKey is the lookup key of t: schema and name, the schema defaulting
// to public as PostgreSQL's does.
func tableKey(t schema.Table) string {
	if t.Schema == "" {
		return "public." + t.Name
	}
	return t.Schema + "." + t.Name
}
