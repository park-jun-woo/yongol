//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what entrySummary — 시험용: 읽은 source(파일 이름@feature)와 진단 코드를 한 줄로 요약한다
package postgres

import (
	"path/filepath"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// entrySummary writes the sources as "name@feature" and the diagnostics as
// their codes, space separated, sources first.
func entrySummary(srcs []source, diags []diagnostic.Diagnostic) string {
	var parts []string
	for _, s := range srcs {
		parts = append(parts, filepath.Base(s.path)+"@"+s.feature)
	}
	for _, d := range diags {
		parts = append(parts, d.Code)
	}
	return strings.Join(parts, " ")
}
