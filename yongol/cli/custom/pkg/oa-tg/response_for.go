//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what responseFor — operation이 상태에 선언한 응답: 그 상태, 그 NXX 범위, default 순(없으면 nil)
package oatg

import (
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
)

// responseFor returns the response op declares for status: the status
// itself, else its NXX range, else default. Nil when none (or op has no
// responses).
func responseFor(op *openapi3.Operation, status int) *openapi3.ResponseRef {
	if op.Responses == nil {
		return nil
	}
	for _, key := range []string{strconv.Itoa(status), strconv.Itoa(status/100) + "XX", "default"} {
		if r := op.Responses.Value(key); r != nil {
			return r
		}
	}
	return nil
}
