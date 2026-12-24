//ff:func feature=openapi type=util control=sequence
//ff:what pathKeys — 문서의 경로 키를 문서에 나온 차례(줄·열, 같으면 이름)로
package openapi

import (
	"cmp"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// pathKeys returns the path keys of t in document order: by the position
// of the key, then by name (keys without a recorded position come first).
func pathKeys(t *openapi3.T) []string {
	if t == nil || t.Paths == nil {
		return nil
	}
	keys := t.Paths.InMatchingOrder()
	at := func(k string) (int, int) {
		o := t.Paths.Value(k).Origin
		if o == nil || o.Key == nil {
			return 0, 0
		}
		return o.Key.Line, o.Key.Column
	}
	slices.SortFunc(keys, func(a, b string) int {
		al, ac := at(a)
		bl, bc := at(b)
		return cmp.Or(cmp.Compare(al, bl), cmp.Compare(ac, bc), cmp.Compare(a, b))
	})
	return keys
}
