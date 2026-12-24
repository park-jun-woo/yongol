//ff:func feature=external type=generator control=iteration dimension=1
//ff:what resultType — 출력 result의 Usage 타입: 가장 낮은 2xx 응답(없으면 2XX)에 JSON 본문이 있을 때 그 스키마 종류, 없으면 ""
package external

import (
	"sort"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
)

// resultType is the Usage type of the output result of op: the kind of
// the JSON schema of its lowest 2xx response (2XX when no 2xx code is
// listed), any when that JSON body has no schema; "" when that response
// has no JSON body or op lists no success: then the do has no output.
func resultType(op *openapi3.Operation) string {
	if op.Responses == nil {
		return ""
	}
	responses := op.Responses.Map()
	var codes []string
	for code := range responses {
		if n, err := strconv.Atoi(code); err == nil && n >= 200 && n <= 299 {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	codes = append(codes, "2XX")
	for _, code := range codes {
		ref := responses[code]
		if ref == nil || ref.Value == nil {
			continue
		}
		media := jsonMedia(ref.Value.Content)
		if media == nil {
			return ""
		}
		return usageType(schemaKind(media.Schema))
	}
	return ""
}
