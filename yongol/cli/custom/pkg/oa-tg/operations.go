//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what operations — app 이름 순으로 각 OpenAPI 문서의 operation을 펼친다(nil 문서·모델은 건너뛴다)
package oatg

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// operations flattens the operations of every app's document, in app
// name order. A nil document or one without a model (it did not load)
// is skipped.
func operations(apis map[string]*openapi.Document) []operation {
	var out []operation
	for _, a := range slices.Sorted(maps.Keys(apis)) {
		if apis[a] == nil || apis[a].T == nil {
			continue
		}
		out = append(out, appOperations(a, apis[a])...)
	}
	return out
}
