//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what rbDiagStrings — 진단을 "코드 수준 단계 상대경로 줄:열" 문자열로 바꾼다
package style

import (
	"fmt"
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// rbDiagStrings renders diags as "CODE level phase rel/path line:col",
// the path relative to dir with forward slashes.
func rbDiagStrings(diags []diagnostic.Diagnostic, dir string) []string {
	var out []string
	for _, d := range diags {
		rel, _ := filepath.Rel(dir, d.File)
		out = append(out, fmt.Sprintf("%s %s %s %s %d:%d", d.Code, d.Level, d.Phase, filepath.ToSlash(rel), d.Line, d.Col))
	}
	return out
}
