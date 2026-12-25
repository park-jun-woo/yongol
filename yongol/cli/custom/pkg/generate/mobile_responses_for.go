//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what mobileResponsesFor — operation의 응답을 상태 순으로(default는 끝). 한 상태의 본문 형식이 여럿이거나 정해지지 않으면 오류
package generate

import (
	"maps"
	"mime"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mobileResponsesFor lists the responses of op, errors included, in the
// order of their status; default sorts after every status. The server
// chooses the media type, so the contract must leave it one.
func mobileResponsesFor(op *openapi3.Operation, pos diagnostic.Pos) ([]mobileResponse, error) {
	var out []mobileResponse
	responses := op.Responses.Map()
	for _, status := range slices.Sorted(maps.Keys(responses)) {
		r := mobileResponse{Status: status}
		if ref := responses[status]; ref != nil && ref.Value != nil {
			types := slices.Sorted(maps.Keys(ref.Value.Content))
			if len(types) > 1 {
				return nil, mobileRefused(pos, "%s: the response %s has several media types (%s)", op.OperationID, status, strings.Join(types, ", "))
			}
			r.Type = strings.Join(types, "")
		}
		if base, _, err := mime.ParseMediaType(r.Type); r.Type != "" && (err != nil || strings.Contains(base, "*")) {
			return nil, mobileRefused(pos, "%s: the response %s has no exact media type (%s)", op.OperationID, status, r.Type)
		}
		out = append(out, r)
	}
	return out, nil
}
