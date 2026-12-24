//ff:func feature=cli type=util control=iteration dimension=1
//ff:what printText — 진단마다 한 줄과 그 아래 들여쓴 fix·basis 줄(printDiagnostic)을 찍고 마지막에 요약 한 줄(check n, lint m)
package cli

import (
	"fmt"
	"io"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// printText prints each diagnostic with its fix and basis lines
// (printDiagnostic), then the summary line.
func printText(w io.Writer, diags []diagnostic.Diagnostic) {
	fixes := codeFixes()
	for _, d := range diags {
		printDiagnostic(w, d, fixes)
	}
	check, lint := countLevels(diags)
	fmt.Fprintf(w, "check %d, lint %d\n", check, lint)
}
