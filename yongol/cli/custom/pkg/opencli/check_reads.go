//ff:func feature=opencli type=rule control=iteration dimension=1
//ff:what checkReads — 업무의 request·query 참조가 해당 명령이 전달할 이름인지 검사한다
package opencli

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/opencli/internal/opencli"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func checkReads(refs []tangdown.Reference, inputs map[string]map[string]string, catalogs map[string]bool, commands map[string]string, help string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, r := range refs {
		keys := inputs[r.Doc]
		if len(r.Steps) < 2 {
			continue
		}
		root, key := r.Steps[0], r.Steps[1]
		ctx := tangine.NewContext()
		ctx.Set("root", root)
		ctx.Set("command", commands[r.Doc])
		ctx.Set("help", help)
		ctx.Set("key", key)
		ctx.Set("kind", r.Kind)
		ctx.Set("bound", keys != nil)
		ctx.Set("input", keys[key])
		ctx.Set("catalog", catalogs[r.Doc])
		if score, _ := policy.CheckingOCV001Read(ctx, nil); score <= 0 {
			continue
		}
		d := issue(r.Pos.File, CodeCommand, fmt.Sprintf("command for %s does not supply %s[%q]", r.Doc, root, key))
		d.Pos = r.Pos
		d.OperationID = r.Doc
		out = append(out, d)
	}
	return out
}
