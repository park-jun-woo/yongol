//ff:func feature=cli type=util control=iteration dimension=1
//ff:what printDiagnostic — 진단 한 줄(Diagnostic.String) 아래에 들여쓴 "  fix: 고치는 법"과 근거마다 "  basis: …"를 찍는다
package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// printDiagnostic prints d on one line, then, indented by two spaces, how
// to fix it ("  fix: ", fixOf) and each line of its Basis ("  basis: ",
// the rule trace or a library's own text). A line break inside a value
// continues on a line indented by four spaces.
func printDiagnostic(w io.Writer, d diagnostic.Diagnostic, fixes map[string]string) {
	fmt.Fprintln(w, d.String())
	if fix := fixOf(d, fixes); fix != "" {
		fmt.Fprintf(w, "  fix: %s\n", strings.ReplaceAll(strings.TrimRight(fix, "\n"), "\n", "\n    "))
	}
	for _, b := range d.Basis {
		fmt.Fprintf(w, "  basis: %s\n", strings.ReplaceAll(strings.TrimRight(b, "\n"), "\n", "\n    "))
	}
}
