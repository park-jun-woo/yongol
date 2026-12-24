//ff:func feature=postgres type=parser control=sequence
//ff:what createOptions — CREATE TABLE의 미지원 절(INHERITS, PARTITION, TEMP 등) 사용 여부
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// createOptions lists the CREATE TABLE clauses the model does not
// represent, each marked with whether s uses it.
func createOptions(s *pg.CreateStmt) []option {
	return []option{
		{len(s.InhRelations) > 0 && s.Partbound == nil, "INHERITS"}, // PARTITION OF also fills InhRelations
		{s.Partbound != nil, "PARTITION OF"},
		{s.Partspec != nil, "PARTITION BY"},
		{s.OfTypename != nil, "OF type"},
		{len(s.Options) > 0, "WITH (storage parameters)"},
		{s.Oncommit != pg.OnCommitAction_ONCOMMIT_NOOP, "ON COMMIT"},
		{s.Tablespacename != "", "TABLESPACE"},
		{s.AccessMethod != "", "USING (table access method)"},
		{s.Relation.GetRelpersistence() != "p", "TEMPORARY/UNLOGGED"},
	}
}
