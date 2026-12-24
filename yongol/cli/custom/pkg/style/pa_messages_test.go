//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what paMessages — 진단들의 메시지와 조언을 줄마다 이어 부분 문자열 검사에 쓴다
package style

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// paMessages joins "message | advice" of every diagnostic, one per line.
func paMessages(diags []diagnostic.Diagnostic) string {
	var b strings.Builder
	for _, d := range diags {
		b.WriteString(d.Message + " | " + d.Advice + "\n")
	}
	return b.String()
}
