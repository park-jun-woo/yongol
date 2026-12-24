//ff:func feature=style type=rule control=iteration dimension=1
//ff:what buildSheet — 시트 하나를 CLI로 빌드한다. 지목된 유틸리티를 지우고 다시 돌려 거부된 유틸리티를 모두 찾는다
package style

import (
	"errors"
	"os/exec"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// buildSheet builds entry until the CLI succeeds. The CLI stops at its
// first error and gives no position, so each error that names an @apply
// utility is mapped back to the utility's positions in the model
// (CSV-010), the utility is blanked in the copy and the CLI runs again.
// Every run blanks at least one utility, so the loop ends. An error that
// names no utility of the sheet is CSV-011, a CLI that does not run CSV-012.
// Every diagnostic of a failed run keeps the run's error and whole output
// as its Basis (cliBasis): the message holds only the error line.
func buildSheet(w *workspace, entry *Sheet, tw Tailwind) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for {
		out, err := runCLI(tw, w.path[entry], w.dir)
		var exit *exec.ExitError
		if err == nil {
			return diags
		}
		basis := cliBasis(err, out)
		if judge(policy.CheckingCSV012, map[string]any{"failed": err != nil, "exited": errors.As(err, &exit)}) {
			d := buildDiag(entry.File, CodeBuildRun, "tailwindcss could not run: "+err.Error())
			d.Basis = basis
			return append(diags, d)
		}
		msg := cliMessage(out)
		hits := w.blank(entry, failingUtility(msg), msg)
		if judge(policy.CheckingCSV011, map[string]any{"hits": len(hits)}) {
			d := buildDiag(entry.File, CodeBuildFailed, "tailwindcss: "+msg)
			d.Basis = basis
			return append(diags, d)
		}
		for i := range hits {
			hits[i].Basis = basis
		}
		diags = append(diags, hits...)
		if err := w.write(); judge(policy.CheckingCSV012, map[string]any{"failed": err != nil}) {
			return append(diags, buildDiag(entry.File, CodeBuildRun, err.Error()))
		}
	}
}
