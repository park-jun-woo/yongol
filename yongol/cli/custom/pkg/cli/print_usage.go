//ff:func feature=cli type=util control=iteration dimension=1
//ff:what printUsage — 사용법 오류 진단(YGC)을 진단마다 한 줄과 들여쓴 fix 줄(printDiagnostic)로 찍는다. 요약 줄은 없다
package cli

import (
	"io"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// printUsage prints the diagnostics of a wrong call like printText does,
// each with its fix line (the YGC code's fix in codes.yaml), but without
// the summary line: they go to stderr and the exit code is 2.
func printUsage(w io.Writer, diags []diagnostic.Diagnostic) {
	fixes := codeFixes()
	for _, d := range diags {
		printDiagnostic(w, d, fixes)
	}
}
