//ff:func feature=postgres type=parser control=sequence
//ff:what queryTableRef — RangeVar를 쓴 그대로의 테이블 참조(schema·이름·별칭·위치)로
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// queryTableRef converts a table reference. No default schema is applied:
// in a query the name may be a WITH member. A database qualifier is
// reported.
func queryTableRef(f *sourceFile, rv *pg.RangeVar) *schema.TableRef {
	if rv.GetCatalogname() != "" {
		f.report(int(rv.GetLocation()), schema.CodeQueryUnsupportedClause, "database-qualified name "+rv.GetCatalogname()+"."+rv.GetSchemaname()+"."+rv.GetRelname()+" is not supported")
	}
	return &schema.TableRef{Schema: rv.GetSchemaname(), Name: rv.GetRelname(), Alias: rv.GetAlias().GetAliasname(), Pos: f.pos(int(rv.GetLocation()))}
}
