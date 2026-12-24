//ff:func feature=generate type=generator control=iteration dimension=2
//ff:what generateDiagnostics — 진단을 선언한 업무마다 목록을 연결하고 앱별 매뉴얼을 쓴다.
package generate

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/internal/check/gate"
	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func generateDiagnostics(app backendApp, arts string) error {
	if app.App.Features == nil {
		return nil
	}
	name := app.Name
	if app.App.OpenCLI != nil {
		name = app.App.OpenCLI.Info.Binary
	}
	var ops []features.Op
	for _, ft := range app.App.Features.Features {
		for _, op := range ft.Ops {
			if len(op.Diagnostics) != 0 {
				ops = append(ops, op)
			}
		}
	}
	if len(ops) == 0 {
		return nil
	}
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." {
		return fmt.Errorf("invalid manual name %q", name)
	}
	for i, op := range ops {
		key := gen.GoIdentExported(op.OperationID)
		flow, ok := app.Flows[key]
		ctx := tangine.NewContext()
		ctx.Set("diagnostics", len(op.Diagnostics))
		ctx.Set("flow", ok)
		if v, _ := gate.CheckingMissingFlow(ctx, nil); v > 0 {
			return fmt.Errorf("%s: diagnostics require TANGDOWN flow %q", name, op.OperationID)
		}
		if err := flow.bindCatalog(op.Diagnostics); err != nil {
			return err
		}
		app.Flows[key] = flow
		ops[i].Diagnostics = slices.Clone(op.Diagnostics)
		for j, entry := range ops[i].Diagnostics {
			ops[i].Diagnostics[j].Explain = manualExplanation(entry.Explain)
			ops[i].Diagnostics[j].Message = strings.ReplaceAll(entry.Message, "\n", "\n    ")
		}
	}
	return renderTemplate("manual.md.tmpl", filepath.Join(arts, name+"-manual.md"), struct {
		Name string
		Ops  []features.Op
	}{name, ops})
}
