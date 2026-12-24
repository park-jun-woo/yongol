//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-001 — op(operationId)가 카탈로그(파일 또는 폴더) 안에서 두 번 나오면 check
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft01DuplicateOp finds an op declared again, in any feature: the
// operationId keys OpenAPI, SSaC and tests, so it must be unique in the catalog; in a
// folder the first declaration may be in another file, named in the message.
func ft01DuplicateOp(doc *Document) []finding {
	var out []finding
	seen := map[string]string{} // op → key path of its first declaration
	declared := keyPresent(seen)
	for _, r := range opRefs(doc) {
		op := r.Op.OperationID
		if featureVerdict(policy.CheckingFTV001, map[string]any{"op": op, "seen": declared(op)}) {
			first := seen[op]
			out = append(out, finding{Path: r.Path + ".op", Message: fmt.Sprintf("op %q is declared twice (first at %s)", op, posRef(doc.Source.At(first), doc.Source.At(r.Path+".op"))), Advice: "Keep one declaration; an op belongs to exactly one feature"})
			continue
		}
		seen[op] = r.Path + ".op"
	}
	return out
}
