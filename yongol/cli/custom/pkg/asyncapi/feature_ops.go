//ff:func feature=asyncapi type=util control=iteration dimension=2
//ff:what featureOps — 카탈로그의 op 전부를 자리와 함께 적힌 순서로
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func featureOps(catalog *features.Document) []featureOp {
	var out []featureOp
	for i, f := range catalog.Features {
		for j, op := range f.Ops {
			out = append(out, featureOp{Op: op, At: fmt.Sprintf("features[%d].ops[%d]", i, j)})
		}
	}
	return out
}
