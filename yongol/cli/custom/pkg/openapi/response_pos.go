//ff:func feature=openapi type=util control=sequence
//ff:what responsePos — 응답의 위치(응답 키, 기록이 없으면 $ref가 가리키는 응답, 그것도 없으면 파일)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// responsePos returns where the response r stands under its operation:
// the key of the reference or inline response, else the key of the
// response it resolves to, else the file path alone.
func responsePos(path string, r *openapi3.ResponseRef) diagnostic.Pos {
	if r.Origin != nil && r.Origin.Key != nil {
		return PosOf(r.Origin.Key)
	}
	if r.Value != nil {
		return originPos(path, r.Value.Origin)
	}
	return diagnostic.Pos{File: path}
}
