//ff:func feature=ftoa type=util control=iteration dimension=2
//ff:what featureOps — features 카탈로그의 op 가운데 HTTP path를 가진 것 전부를 파일 순서로 펼친다(위치는 Source 키 경로에서)
package ftoa

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
)

// featureOps flattens the ops of every feature of f in catalog order,
// leaving out those without an HTTP path (unroutedOps),
// taking each position from the key path features[i].ops[j].
func featureOps(f *features.Document) []featureOp {
	var out []featureOp
	for i, ft := range f.Features {
		for j, op := range ft.Ops {
			key := fmt.Sprintf("features[%d].ops[%d]", i, j)
			if _, ok := f.PathAt(op, features.DoorHTTP); !ok {
				continue
			}
			out = append(out, featureOp{ID: op.OperationID, Public: op.Public, At: f.Source.At(key + ".op"), PublicAt: f.Source.At(key + ".public")})
		}
	}
	return out
}
