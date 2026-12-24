//ff:type feature=schema type=model
//ff:what Dialect — DDL을 쓴 데이터베이스 종류(postgres, mysql …)
package schema

// Dialect names the database engine a DDL was written for.
type Dialect string

// DialectPostgres is PostgreSQL (pkg/postgres).
const DialectPostgres Dialect = "postgres"
