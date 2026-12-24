//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTV-003 — op가 PascalCase 식별자(대문자로 시작, 영숫자)가 아니면 check
package features

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/features/internal/features"
)

// ft04OpPascalCase finds an op that is not a PascalCase identifier. The op
// becomes the operationId, the Go handler name and the SSaC file name, so
// it must not hold "_", "-", "/" or "..".
func ft04OpPascalCase(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		op := r.Op.OperationID
		if !featureVerdict(policy.CheckingFTV003, map[string]any{"op": op}) {
			continue
		}
		out = append(out, finding{Path: r.Path + ".op", Message: fmt.Sprintf("op %q must be PascalCase (an upper-case letter, then letters and digits)", op), Advice: "Write the operationId like CreatePost"})
	}
	return out
}
