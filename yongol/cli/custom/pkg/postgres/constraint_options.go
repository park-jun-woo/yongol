//ff:func feature=postgres type=parser control=sequence
//ff:what constraintOptions — 제약의 미지원 절(DEFERRABLE, NOT VALID, INCLUDE 등) 사용 여부
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// constraintOptions lists the constraint clauses the model does not
// represent, each marked with whether c uses it.
func constraintOptions(c *pg.Constraint) []option {
	return []option{
		{c.Deferrable, "DEFERRABLE"},
		{c.Initdeferred, "INITIALLY DEFERRED"},
		{c.SkipValidation, "NOT VALID"},
		{c.IsNoInherit, "NO INHERIT"},
		{c.NullsNotDistinct, "NULLS NOT DISTINCT"},
		{len(c.Including) > 0, "INCLUDE"},
		{len(c.Options) > 0, "WITH (index parameters)"},
		{c.Indexname != "", "USING INDEX"},
		{c.Indexspace != "", "USING INDEX TABLESPACE"},
		{len(c.FkDelSetCols) > 0, "ON DELETE SET NULL/DEFAULT (columns)"},
		{c.FkMatchtype != "" && c.FkMatchtype != "s", "MATCH FULL/PARTIAL"},
	}
}
