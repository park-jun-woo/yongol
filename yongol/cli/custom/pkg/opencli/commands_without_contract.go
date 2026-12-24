//ff:func feature=opencli type=rule control=iteration dimension=2
//ff:what commandsWithoutContract — OpenCLI 계약이 없는 app의 features에서 명령 path를 가진 op를 카탈로그 위치로 알린다
package opencli

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// commandsWithoutContract reports every op of catalog that has a command
// path, for an app without api/opencli.yaml.
func commandsWithoutContract(catalog *features.Document) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for i, f := range catalog.Features {
		for j, op := range f.Ops {
			path, ok := catalog.PathAt(op, features.DoorCLI)
			if !ok {
				continue
			}
			d := issue("", CodeFeature, fmt.Sprintf("features op %q has the command path %q, but its app has no api/opencli.yaml", op.OperationID, path))
			d.Pos = catalog.Source.At(fmt.Sprintf("features[%d].ops[%d].path", i, j))
			out = append(out, d)
		}
	}
	return out
}
