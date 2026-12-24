//ff:func feature=tgmf type=rule control=iteration dimension=2
//ff:what TGMFV-004 — TANGDOWN 문서가 tangstd session·cache·file을 참조하는데 manifest에 그 블록(session:·cache:·file:)이 없음(위치: 참조 경로)
package tgmf

import (
	"fmt"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mf/internal/tgmf"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// tgmfv004BackendNotDeclared finds tangdown:참조 lines naming tangstd/session,
// tangstd/cache or tangstd/file when the manifest has no block of that
// name: those packages keep their store in a model the server must set up
// from the block (Init), and without it every call fails with "model not
// configured".
func tgmfv004BackendNotDeclared(in *input) []finding {
	builtins := sortedKeys(in.Backends)
	var declared []string
	for _, name := range builtins {
		if in.Backends[name] {
			declared = append(declared, name)
		}
	}
	var out []finding
	for _, d := range in.Docs {
		for _, s := range d.AST.Sees {
			name, ok := strings.CutPrefix(s.Package, "tangstd/")
			ctx := tangine.NewContext()
			ctx.Set("backend", name)
			ctx.Set("builtins", builtins)
			ctx.Set("declared", declared)
			ctx.Set("standard", ok)
			if score, _ := policy.CheckingTGMFV004(ctx, nil); score <= 0 {
				continue
			}
			out = append(out, finding{Pos: spanPos(d.Path, s.PackageSpan, s.Line, s.Col), Message: fmt.Sprintf("%q refers to %s, but manifest.yaml has no %s: block", s.Alias, s.Package, name), Advice: fmt.Sprintf("Declare the %s: block in manifest.yaml (its backend), or stop using %s", name, s.Package)})
		}
	}
	return out
}
