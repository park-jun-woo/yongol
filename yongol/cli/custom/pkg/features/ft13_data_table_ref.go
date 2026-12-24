//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-012 — op·구독 처리기 data의 테이블이 tables에 없으면 check
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft13DataTableRef finds an op or topic handler data entry naming a table missing from
// tables: the GUI could not show its display name.
func ft13DataTableRef(doc *Document) []finding {
	var out []finding
	tableExists := keyPresent(doc.Tables)
	for _, r := range dataRefs(doc) {
		for _, table := range sortedKeys(r.Data) {
			if featureVerdict(policy.CheckingFTV012, map[string]any{"tableFound": tableExists(table)}) {
				out = append(out, finding{Path: r.Path + ".data." + table, Message: fmt.Sprintf("%s %q uses table %q, which is not in tables", r.What, r.Name, table), Advice: fmt.Sprintf("Add %q to tables or correct the table name", table)})
			}
		}
	}
	return out
}
