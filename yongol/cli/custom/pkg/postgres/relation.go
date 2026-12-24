//ff:func feature=postgres type=parser control=sequence
//ff:what relation — RangeVar에서 (schema, 테이블 이름)을 얻는다. 생략한 schema는 public
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// defaultSchema is the schema an unqualified name resolves to under
// PostgreSQL's default search_path.
const defaultSchema = "public"

// relation returns the schema and name of a table reference. An
// unqualified name gets defaultSchema; a database (catalog) qualifier is
// reported.
func relation(f *sourceFile, rv *pg.RangeVar) (string, string) {
	if rv.GetCatalogname() != "" {
		f.report(int(rv.GetLocation()), schema.CodeUnsupportedClause, "database-qualified name "+rv.GetCatalogname()+"."+rv.GetSchemaname()+"."+rv.GetRelname()+" is not supported")
	}
	if rv.GetSchemaname() == "" {
		return defaultSchema, rv.GetRelname()
	}
	return rv.GetSchemaname(), rv.GetRelname()
}
