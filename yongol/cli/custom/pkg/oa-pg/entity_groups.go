//ff:func feature=oapg type=util control=iteration dimension=1
//ff:what entityGroups — 엔티티를 돌려주는 성공 응답을 (app 문서, 엔티티)마다 묶는다(처음 나온 순서)
package oapg

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// entityGroups collects, operation by operation (operations), the
// success responses (successSchemaRef) that return an entity
// (responseEntity) and groups them by app document and entity, groups
// in the order they first appear.
func entityGroups(in *input) [][]entityResponse {
	type key struct {
		doc    *openapi.Document
		entity string
	}
	var order []key
	groups := map[key][]entityResponse{}
	for _, o := range operations(in) {
		ref := successSchemaRef(o.Op)
		if ref == nil {
			continue
		}
		entity := responseEntity(in, o.Doc, ref)
		if entity == "" {
			continue
		}
		r := entityResponse{Op: o, Entity: entity, Shape: "$ref " + entity, Inline: ref.Ref == ""}
		if r.Inline {
			r.Shape = "inline {" + strings.Join(sortedKeys(ref.Value.Properties), ", ") + "}"
		}
		k := key{o.Doc, entity}
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], r)
	}
	out := make([][]entityResponse, 0, len(order))
	for _, k := range order {
		out = append(out, groups[k])
	}
	return out
}
