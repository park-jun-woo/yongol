//ff:func feature=stoa type=util control=iteration dimension=1
//ff:what mediaSchema — 본문 내용의 스키마(application/json, 아니면 multipart/form-data, 아니면 이름 순 첫 내용 유형), 없으면 nil
package stoa

import (
	"maps"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// mediaSchema returns the schema of content: application/json first, then
// multipart/form-data, then the first content type in name order. It is
// nil when there is none or it is unresolved.
func mediaSchema(content openapi3.Content) *openapi3.Schema {
	keys := append([]string{"application/json", "multipart/form-data"}, slices.Sorted(maps.Keys(content))...)
	for _, k := range keys {
		m := content.Get(k)
		if m != nil && m.Schema != nil {
			return m.Schema.Value
		}
	}
	return nil
}
