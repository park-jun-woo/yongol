//ff:func feature=generate type=parser control=iteration dimension=2
//ff:what authzOperations — 실제 HTTP 경로 접두사와 OpenAPI 템플릿을 결합하고 메서드별 작업을 수집한다
package generate

import (
	"fmt"
	"path"
	"strings"
)

func authzOperations(app backendApp) ([]authzOperation, error) {
	var ops []authzOperation
	for route, item := range app.App.OpenAPI.T.Paths.Map() {
		pattern := path.Join("/", app.Eff.RoutePrefix, route)
		if pattern != "/" && strings.HasSuffix(route, "/") {
			pattern += "/"
		}
		for method, op := range item.Operations() {
			if op.OperationID == "" {
				return nil, fmt.Errorf("authz.json: missing operationId for %s %s", method, pattern)
			}
			ops = append(ops, authzOperation{Method: method, Path: pattern, OperationID: op.OperationID})
		}
	}
	return ops, nil
}
