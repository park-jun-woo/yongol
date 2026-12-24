//ff:func feature=opencli type=rule control=iteration dimension=2
//ff:what CheckServices — 실행 가능한 각 명령이 이 앱의 업무 하나를 가리키는지 대조
package opencli

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/internal/check"
	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func CheckServices(doc *Document, services *tangdown.Set, catalogs map[string]bool) []diagnostic.Diagnostic {
	endpoints := map[string]int{}
	for _, d := range services.Docs {
		if d.AST == nil || d.Kind != tangdown.KindFlow {
			continue
		}
		for _, ep := range d.AST.Provides {
			endpoints[ep.Name]++
		}
	}
	var out []diagnostic.Diagnostic
	inputs := map[string]map[string]string{}
	commands := map[string]string{}
	for _, cmd := range doc.Commands {
		if cmd.OperationID == "" {
			continue
		}
		inputs[cmd.OperationID] = doc.inputKeys(cmd)
		help := tangine.NewContext()
		help.Set("command", cmd.CommandLine)
		help.Set("help", doc.Info.Binary+" help")
		help.Set("input", inputs[cmd.OperationID]["usage-error"])
		if score, _ := policy.CheckingOCV001Help(help, nil); score > 0 {
			out = append(out, issue(doc.Path, CodeCommand, "usage-error is reserved for parser errors on the root help command"))
		}
		commands[cmd.OperationID] = cmd.CommandLine
		ctx := tangine.NewContext()
		ctx.Set("matches", endpoints[cmd.OperationID])
		score, _ := check.CheckingUnboundcommand(ctx, nil)
		if score > 0 {
			d := issue(doc.Path, CodeEndpoint, fmt.Sprintf("command %q requires one TANGDOWN endpoint %q, found %d", cmd.CommandLine, cmd.OperationID, endpoints[cmd.OperationID]))
			d.OperationID = cmd.OperationID
			out = append(out, d)
		}
	}
	return append(out, checkReads(services.References(), inputs, catalogs, commands, doc.Info.Binary+" help")...)
}
