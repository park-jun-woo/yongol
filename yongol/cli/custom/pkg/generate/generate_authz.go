//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAuthz — 서비스의 OpenAPI 인가 대상을 경로·메서드 순으로 authz.json에 쓴다
package generate

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

// Only OpenAPI operations describe generated routes. Observations, custom
// hooks and security declarations never grant access or add extra targets.
func generateAuthz(arts, service string, apps []backendApp) error {
	var operations []authzOperation
	for _, app := range apps {
		rows, err := authzOperations(app)
		if err != nil {
			return err
		}
		operations = append(operations, rows...)
	}
	if len(operations) == 0 || service == "" {
		return nil
	}
	slices.SortFunc(operations, func(a, b authzOperation) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method))
	})
	for i, op := range operations {
		if i > 0 && operations[i-1].Path == op.Path && operations[i-1].Method == op.Method {
			return fmt.Errorf("authz.json: duplicate route %s %s", op.Method, op.Path)
		}
	}
	data, err := json.MarshalIndent(struct {
		Schema     string           `json:"schema"`
		Service    string           `json:"service"`
		Operations []authzOperation `json:"operations"`
	}{"yongol-authz/v1", service, operations}, "", "  ")
	if err != nil {
		return err
	}
	return writeFiles(arts, map[string][]byte{"authz.json": append(data, '\n')})
}
