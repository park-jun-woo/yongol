//ff:func feature=ftoa type=util control=sequence
//ff:what newInput — features 카탈로그와 app OpenAPI 문서를 규칙 입력으로 펼친다
package ftoa

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// newInput flattens f and apis into the rule input.
func newInput(f *features.Document, apis map[string]*openapi.Document) *input {
	return &input{Ops: featureOps(f), Unrouted: unroutedOps(f), Operations: operations(apis)}
}
