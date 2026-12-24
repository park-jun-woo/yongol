//ff:type feature=generate type=model
//ff:what sqlcEntry — 사용자 sqlc.yaml의 sql 항목 하나에서 yongl gen이 검사하는 것(schema·queries 경로 목록, gen.go.sql_package)
package generate

// sqlcEntry is what Check reads of one sql entry of the user's sqlc.yaml:
// the schema and queries paths (a string or a list in sqlc.yaml) and
// gen.go.sql_package.
type sqlcEntry struct {
	Schema     []string
	Queries    []string
	SQLPackage string
}
