//ff:func feature=huoa type=util control=sequence
//ff:what responsePos — operation responses에서 상태 키의 위치(기록이 없으면 responses 필드 위치)
package huoa

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// responsePos is the position of the status key in op's responses (a
// $ref response keeps the origin of the reference, so the key is still
// the one under the operation), else of op's responses field.
func responsePos(op *openapi3.Operation, key string) diagnostic.Pos {
	r := op.Responses.Value(key)
	if r == nil || r.Origin == nil || r.Origin.Key == nil {
		return fieldPos(op, "responses")
	}
	return openapi.PosOf(r.Origin.Key)
}
