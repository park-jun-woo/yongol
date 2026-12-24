//ff:func feature=postgres type=parser control=sequence
//ff:what convertTypeName — 열 타입을 정규 이름·원문 타입·중립 분류로 바꾼다(serial은 NOT NULL)
package postgres

import (
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertTypeName fills the type part of a column from its TypeName: the
// canonical type name (pg_catalog dropped, aliases resolved), RawType and
// the neutral Type. Serial types also make the column NOT NULL, as
// PostgreSQL does.
func convertTypeName(f *sourceFile, tn *pg.TypeName) schema.Column {
	loc := int(tn.GetLocation())
	names := stringList(tn.GetNames())
	if len(names) > 1 && names[0] == "pg_catalog" {
		names = names[1:]
	}
	name := strings.Join(names, ".")
	if alias, ok := typeAliases[name]; ok {
		name = alias
	}
	reportOptions(f, loc, "type "+name, []option{{tn.GetSetof(), "SETOF"}, {tn.GetPctType(), "%TYPE"}})
	mods := typeMods(f, tn.GetTypmods(), loc)
	dims := len(tn.GetArrayBounds())
	_, serial := serialTypes[name]
	return schema.Column{Type: classifyType(name, mods, dims), RawType: rawType(name, mods, dims), NotNull: serial}
}
