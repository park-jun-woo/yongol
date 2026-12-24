//ff:func feature=cli type=test-helper control=iteration dimension=1
//ff:what firstCheck — 진단 중 첫 check 수준의 코드(없으면 "")
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// firstCheck returns the code of the first check-level diagnostic.
func firstCheck(diags []diagnostic.Diagnostic) string {
	for _, d := range diags {
		if d.Level == diagnostic.LevelCheck {
			return d.Code
		}
	}
	return ""
}
