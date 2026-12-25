//ff:func feature=generate type=parser control=sequence
//ff:what mobileRequestFor — operation이 보낼 요청 본문의 형식과 필수 여부. 보낼 수 없는 본문은 필수면 오류, 선택이면 없는 것으로 본다
package generate

import (
	"maps"
	"mime"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mobileRequestFor chooses the media type of the body of op: the client may
// send any the contract lists, so application/json when it is there, else
// the first in name order. multipart needs a boundary and a range (image/*)
// is no type to send. GET and HEAD carry no body.
func mobileRequestFor(op *openapi3.Operation, method string, pos diagnostic.Pos) (typ string, required bool, err error) {
	if op.RequestBody == nil || op.RequestBody.Value == nil {
		return "", false, nil
	}
	body := op.RequestBody.Value
	types := slices.DeleteFunc(slices.Sorted(maps.Keys(body.Content)), func(t string) bool {
		base, _, err := mime.ParseMediaType(t)
		return err != nil || strings.Contains(base, "*") || strings.HasPrefix(base, "multipart/")
	})
	if method == "GET" || method == "HEAD" {
		types = nil
	}
	if len(types) == 0 && body.Required {
		return "", false, mobileRefused(pos, "%s: the required request body of %s has no media type mobile apps can send (multipart, media ranges and bodies of GET and HEAD are not supported)", op.OperationID, method)
	}
	if len(types) == 0 {
		return "", false, nil
	}
	if slices.Contains(types, "application/json") {
		return "application/json", body.Required, nil
	}
	return types[0], body.Required, nil
}
