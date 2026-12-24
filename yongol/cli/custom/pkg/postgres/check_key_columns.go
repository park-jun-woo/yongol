//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what checkKeyColumns — 외래키·인덱스·enum CHECK가 가리키는 열이 테이블에 있는지 확인한다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkKeyColumns reports columns named by t's foreign keys, plain index
// keys and enum CHECKs that t does not have.
func checkKeyColumns(t *schema.Table) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, fk := range t.ForeignKeys {
		diags = append(diags, missingColumns(t, fk.Columns, fk.Pos, "FOREIGN KEY")...)
	}
	for _, ix := range t.Indexes {
		diags = append(diags, missingColumns(t, indexColumns(ix), ix.Pos, "index")...)
	}
	for _, ck := range t.Checks {
		diags = append(diags, missingColumns(t, nonEmpty(ck.Column), ck.Pos, "CHECK")...)
	}
	return diags
}
