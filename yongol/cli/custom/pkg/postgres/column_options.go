//ff:func feature=postgres type=parser control=sequence
//ff:what columnOptions — 열 정의의 미지원 절(COLLATE, COMPRESSION 등) 사용 여부
package postgres

import pg "github.com/pganalyze/pg_query_go/v6"

// columnOptions lists the column definition clauses the model does not
// represent, each marked with whether cd uses it.
func columnOptions(cd *pg.ColumnDef) []option {
	return []option{
		{cd.CollClause != nil, "COLLATE"},
		{cd.Compression != "", "COMPRESSION"},
		{cd.StorageName != "", "STORAGE"},
		{len(cd.Fdwoptions) > 0, "OPTIONS"},
	}
}
