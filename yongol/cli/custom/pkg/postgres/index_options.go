//ff:func feature=postgres type=parser control=sequence
//ff:what indexOptions — CREATE INDEX의 미지원 절(INCLUDE, WITH, TABLESPACE 등) 사용 여부
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// indexOptions lists the CREATE INDEX clauses the model does not
// represent, each marked with whether s uses it.
func indexOptions(s *pg.IndexStmt) []option {
	return []option{
		{len(s.IndexIncludingParams) > 0, "INCLUDE"},
		{len(s.Options) > 0, "WITH (index parameters)"},
		{s.TableSpace != "", "TABLESPACE"},
		{s.NullsNotDistinct, "NULLS NOT DISTINCT"},
	}
}
