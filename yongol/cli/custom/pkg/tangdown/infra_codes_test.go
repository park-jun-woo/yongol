//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what infraCodes — 진단 목록을 "줄:코드" 낱말을 띄어 이은 문자열로 줄인다
package tangdown

import (
	"fmt"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// infraCodes renders diags as "line:code" words joined by spaces, in
// order, so a test compares what was reported where in one string.
func infraCodes(diags []diagnostic.Diagnostic) string {
	words := make([]string, 0, len(diags))
	for _, d := range diags {
		words = append(words, fmt.Sprintf("%d:%s", d.Line, d.Code))
	}
	return strings.Join(words, " ")
}
