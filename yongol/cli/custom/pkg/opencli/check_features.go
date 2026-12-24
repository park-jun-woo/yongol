//ff:func feature=opencli type=rule control=iteration dimension=2
//ff:what CheckFeatures — 모든 명령과 features의 op·경로를 양방향으로 확인
package opencli

import (
	"fmt"
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckFeatures compares the commands of doc with the ops of catalog that
// have a command path (features.DoorCLI), both ways; ops of another door
// are the business of their own contract. A nil doc is an app without
// api/opencli.yaml in a project with several contracts: every op with a
// command path is reported at its place in the catalog.
func CheckFeatures(doc *Document, catalog *features.Document) []diagnostic.Diagnostic {
	if doc == nil {
		return commandsWithoutContract(catalog)
	}
	ops := map[string]features.Op{}
	paths := map[string]string{} // op → its command path, only when it has one
	for _, f := range catalog.Features {
		for _, op := range f.Ops {
			ops[op.OperationID] = op
			if path, ok := catalog.PathAt(op, features.DoorCLI); ok {
				paths[op.OperationID] = path
			}
		}
	}
	actions := map[string]bool{}
	var out []diagnostic.Diagnostic
	for _, cmd := range doc.Commands {
		if cmd.OperationID == "" {
			continue
		}
		ctx := tangine.NewContext()
		ctx.Set("featurePath", paths[cmd.OperationID])
		ctx.Set("commandPath", cmd.CommandLine)
		score, _ := check.CheckingMismatchedcommand(ctx, nil)
		if score > 0 {
			out = append(out, issue(doc.Path, CodeFeature, fmt.Sprintf("command %q needs features op %q with the same path", cmd.CommandLine, cmd.OperationID)))
		}
		reserved := tangine.NewContext()
		reserved.Set("diagnostics", len(ops[cmd.OperationID].Diagnostics))
		reserved.Set("catalog", doc.inputKeys(cmd)["catalog"])
		if score, _ := policy.CheckingOCV001Catalog(reserved, nil); score > 0 {
			out = append(out, issue(doc.Path, CodeCommand, fmt.Sprintf("command %q reserves catalog for diagnostics; rename the argument or flag", cmd.CommandLine)))
		}
		actions[cmd.OperationID] = true
	}
	for _, op := range slices.Sorted(maps.Keys(paths)) {
		ctx := tangine.NewContext()
		ctx.Set("actions", actions)
		ctx.Set("operation", op)
		if score, _ := policy.CheckingFTOCV001Missing(ctx, nil); score <= 0 {
			continue
		}
		out = append(out, issue(doc.Path, CodeFeature, fmt.Sprintf("features op %q has no command %q", op, paths[op])))
	}
	return out
}
