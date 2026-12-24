//ff:func feature=cli type=util control=iteration dimension=1
//ff:what withCode — 진단 중 코드가 code인 것만
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// withCode keeps the diagnostics of diags whose code is code.
func withCode(diags []diagnostic.Diagnostic, code string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}
