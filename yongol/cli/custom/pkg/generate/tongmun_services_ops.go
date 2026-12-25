//ff:func feature=generate type=util control=iteration dimension=2
//ff:what tongmunServicesOps — X-Tongmun-Services 헤더를 선언한 op(경로에 선언한 것 포함, operationId)
package generate

import (
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// tongmunServicesOps returns the operationIds of doc whose parameters, their
// own or those of their path, have the header X-Tongmun-Services.
func tongmunServicesOps(doc *openapi3.T) []string {
	declares := func(p *openapi3.ParameterRef) bool {
		return p.Value != nil && p.Value.In == openapi3.ParameterInHeader && strings.EqualFold(p.Value.Name, "X-Tongmun-Services")
	}
	var ops []string
	for _, item := range doc.Paths.Map() {
		for _, op := range item.Operations() {
			if slices.ContainsFunc(item.Parameters, declares) || slices.ContainsFunc(op.Parameters, declares) {
				ops = append(ops, op.OperationID)
			}
		}
	}
	return ops
}
