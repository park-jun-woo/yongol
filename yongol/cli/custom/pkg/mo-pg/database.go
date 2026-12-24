//ff:type feature=mopg type=model
//ff:what database — DB 하나의 DDL 테이블과 모델 쿼리
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// database is one dbs/<Name>/ folder: its DDL tables and its model
// queries. A query is compiled against the tables of its own database
// only.
type database struct {
	Name    string
	Tables  []schema.Table
	Queries []schema.Query
}
