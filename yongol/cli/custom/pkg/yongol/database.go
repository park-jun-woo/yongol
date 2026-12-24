//ff:type feature=orchestrator type=model
//ff:what Database — 데이터베이스 하나의 DDL 테이블과 sqlc 쿼리
package yongol

import "github.com/park-jun-woo/yongol/pkg/schema"

// Database holds the parse results of one database: its DDL tables and
// its sqlc queries. Connection settings and read replicas are runtime
// configuration and are not stored here.
type Database struct {
	Name    string         // the name of its folder specs/dbs/<name>/
	Dialect schema.Dialect // engine the DDL is written for (postgres, the only one)
	Tables  []schema.Table // identified by (Name, Table.Schema, Table.Name)
	Queries []schema.Query // sqlc queries, identified by (Name, Query.Name)
}
