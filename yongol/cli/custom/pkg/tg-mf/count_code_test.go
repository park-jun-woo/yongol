//ff:func feature=tgmf type=test-helper control=iteration dimension=1
//ff:what countCode — 진단 중 코드 code의 개수
package tgmf

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func countCode(diags []diagnostic.Diagnostic, code string) int {
	n := 0
	for _, d := range diags {
		if d.Code == code {
			n++
		}
	}
	return n
}
