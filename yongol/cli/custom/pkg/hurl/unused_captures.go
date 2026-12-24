//ff:func feature=hurl type=rule control=iteration dimension=2
//ff:what unusedCaptures — HUL-002: [Captures] 변수를 같은 파일 뒤 항목과 같은 응답에서 읽지 않는다
package hurl

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/hurl/internal/hurl"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// unusedCaptures reports, at the capture, every [Captures] variable of f
// that neither the entries after it nor the response that captures it
// (its asserts run after its captures) read. A capture name holding a
// placeholder is not judged.
func unusedCaptures(f *File) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for i, e := range f.Entries {
		if e.Response == nil {
			continue
		}
		later := variableUses(f.Entries[i+1:])
		response := variableUses(e.Response)
		for _, c := range responseCaptures(e.Response) {
			name, ok := literalText(c.Name)
			ctx := tangine.NewContext()
			ctx.Set("literal", ok)
			ctx.Set("name", name)
			ctx.Set("response", response)
			ctx.Set("later", later)
			if score, _ := policy.CheckingHUL002(ctx, nil); score <= 0 {
				continue
			}
			diags = append(diags, diagnostic.Diagnostic{Pos: c.Pos, Phase: diagnostic.PhaseValidate, Code: CodeUnusedCapture, Level: diagnostic.LevelLint, Message: fmt.Sprintf("captured variable %q is not used later in the file", name), Advice: "use it in a later request or assert of the same file, or remove the capture"})
		}
	}
	return diags
}
