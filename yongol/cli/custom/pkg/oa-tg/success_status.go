//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what successStatus — operation의 성공 상태: 선언한 정확한 2xx 가운데 가장 작은 것(없으면 0)
package oatg

import (
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
)

// successStatus is the status the generated server answers response.JSON
// with: the smallest exact 2xx status op declares (ranges and default do
// not count), 0 when it declares none.
func successStatus(op *openapi3.Operation) int {
	for _, k := range statusKeys(op) {
		if n, err := strconv.Atoi(k); err == nil && n >= 200 && n < 300 {
			return n
		}
	}
	return 0
}
