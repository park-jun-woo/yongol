//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what codesText — 진단 코드들을 공백으로 이은 문자열(시험의 포함 확인용)
package cli

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// codesText joins the codes of diags with spaces.
func codesText(diags []diagnostic.Diagnostic) string {
	codes := make([]string, 0, len(diags))
	for _, d := range diags {
		codes = append(codes, d.Code)
	}
	return strings.Join(codes, " ")
}
