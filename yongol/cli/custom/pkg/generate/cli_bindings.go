//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what cliBindings — 명령 경로마다 TANGDOWN 업무를 찾고 같은 패키지의 import는 공유한다.
package generate

import (
	"fmt"

	"github.com/tangine/tangcore/go/pkg/gen"
)

func cliBindings(app backendApp, module string, db bool) (cliData, error) {
	d := cliData{Module: module, DB: db, Document: app.App.OpenCLI, Imports: map[string]string{}, Flows: map[string]flowRef{}}
	for _, command := range d.Document.Commands {
		if command.OperationID == "" {
			continue
		}
		flow, ok := app.Flows[gen.GoIdentExported(command.OperationID)]
		if !ok {
			return d, fmt.Errorf("%s: %q has no TANGDOWN flow %q", d.Document.Path, command.CommandLine, command.OperationID)
		}
		if d.Imports[flow.Import] == "" {
			d.Imports[flow.Import] = flow.Alias
		}
		flow.Alias = d.Imports[flow.Import]
		if command.CommandLine == d.Document.Info.Binary+" help" && app.App.Services != nil {
			flow.UsageError = readsUsageError(app.App.Services, command.OperationID)
		}
		d.Flows[command.CommandLine] = flow
	}
	return d, nil
}
