//ff:func feature=cli type=util control=iteration dimension=1
//ff:what printJSON — 진단을 JSON 배열로 찍는다(없으면 []). advice는 진단의 Advice, 없으면 그 코드의 codes.yaml fix
package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// printJSON prints diags as an indented JSON array, [] when empty. Like
// the text output, advice is the diagnostic's own Advice or else the fix
// of its code (fixOf), so every element says how to fix it.
func printJSON(w io.Writer, diags []diagnostic.Diagnostic) {
	fixes := codeFixes()
	out := make([]jsonDiagnostic, 0, len(diags))
	for _, d := range diags {
		out = append(out, jsonDiagnostic{
			File: d.File, Line: d.Line, Col: d.Col, Code: d.Code, Level: string(d.Level), Phase: string(d.Phase),
			Message: d.Message, Advice: fixOf(d, fixes), Basis: d.Basis, OperationID: d.OperationID,
		})
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Fprintln(w, string(b))
}
