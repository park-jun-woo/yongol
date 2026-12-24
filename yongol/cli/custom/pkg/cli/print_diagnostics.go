//ff:func feature=cli type=util control=selection
//ff:what printDiagnostics — 진단을 정렬해 JSON 배열 또는 줄 꼴로 찍는다
package cli

import (
	"io"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// printDiagnostics sorts diags and prints them as printJSON or printText.
func printDiagnostics(w io.Writer, diags []diagnostic.Diagnostic, asJSON bool) {
	diagnostic.Sort(diags)
	switch {
	case asJSON:
		printJSON(w, diags)
	default:
		printText(w, diags)
	}
}
