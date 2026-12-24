//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-014 — op·구독 처리기 data의 CRUD 값이 C·R·U·D 순서 조합이 아니면 check(빈 값, 다른 글자, 순서·중복)
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft15CRUDValue finds an op or topic handler data value that crudProblem rejects.
func ft15CRUDValue(doc *Document) []finding {
	var out []finding
	for _, r := range dataRefs(doc) {
		for _, table := range sortedKeys(r.Data) {
			if featureVerdict(policy.CheckingFTV014, map[string]any{"crud": string(r.Data[table])}) {
				msg := crudProblem(r.Data[table])
				out = append(out, finding{Path: r.Path + ".data." + table, Message: fmt.Sprintf("data %s: %q %s", table, r.Data[table], msg), Advice: "Write the letters C, R, U, D the op or handler does to the table, in that order (e.g. CR)"})
			}
		}
	}
	return out
}
