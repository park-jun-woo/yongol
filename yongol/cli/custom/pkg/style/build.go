//ff:func feature=style type=rule control=iteration dimension=1
//ff:what Build — 공식 Tailwind v4 CLI로 시트를 빌드해 @apply 유틸리티가 실제로 있는지 확인한다(CLI 없으면 CSL-007 하나)
package style

import (
	"os"
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Build checks the @apply utilities with the official Tailwind CSS v4 CLI
// instead of a Go copy of Tailwind's utility list. The app's sheet is
// built from a copy in a temporary directory; the specs tree is not
// written. set must come from a parse without check-level diagnostics. No
// CLI (tw.CLI empty) is one CSL-007 lint. No sheet, nothing to build.
func Build(set *Set, tw Tailwind) []diagnostic.Diagnostic {
	if set == nil || set.Shared == nil {
		return nil
	}
	if judge(policy.CheckingCSL007, map[string]any{"cli": tw.CLI}) {
		return []diagnostic.Diagnostic{buildDiag(set.Shared.File, CodeBuildSkipped, "Tailwind CLI not given: @apply utilities were not built")}
	}
	dir, err := os.MkdirTemp("", "yongol-style-")
	if judge(policy.CheckingCSV012, map[string]any{"failed": err != nil}) {
		return []diagnostic.Diagnostic{buildDiag(set.Shared.File, CodeBuildRun, err.Error())}
	}
	defer os.RemoveAll(dir)
	w, err := newWorkspace(set, dir)
	if judge(policy.CheckingCSV012, map[string]any{"failed": err != nil}) {
		return []diagnostic.Diagnostic{buildDiag(set.Shared.File, CodeBuildRun, err.Error())}
	}
	var diags []diagnostic.Diagnostic
	for _, s := range w.sheets {
		diags = append(diags, buildSheet(w, s, tw)...)
	}
	diagnostic.Sort(diags)
	return slices.CompactFunc(diags, diagnostic.Equal)
}
