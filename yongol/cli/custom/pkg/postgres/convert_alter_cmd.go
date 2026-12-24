//ff:func feature=postgres type=parser control=selection
//ff:what convertAlterCmd — ALTER TABLE 하위 명령 하나(ADD COLUMN·ADD CONSTRAINT)를 넣고 그 밖은 진단한다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertAlterCmd adds what one ALTER TABLE subcommand adds to t. Only
// ADD COLUMN and ADD CONSTRAINT describe the schema additively; every
// other subcommand is reported at the statement start.
func convertAlterCmd(f *sourceFile, t *schema.Table, cmd *pg.AlterTableCmd, stmtStart int) (element, bool) {
	switch cmd.Subtype {
	case pg.AlterTableType_AT_AddColumn:
		return addColumn(f, t, cmd.Def.GetColumnDef()), true
	case pg.AlterTableType_AT_AddConstraint:
		return addTableConstraint(f, t, cmd.Def.GetConstraint()), true
	}
	f.report(stmtStart, schema.CodeUnsupportedClause, "ALTER TABLE "+t.Name+" subcommand "+cmd.Subtype.String()+" is not supported")
	return element{}, false
}
