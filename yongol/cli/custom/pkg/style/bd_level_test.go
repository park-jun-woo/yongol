//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what bdLevel — 진단 가운데 주어진 수준(check·lint)인 것만 순서대로 고른다
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// bdLevel returns the diagnostics of level, in order.
func bdLevel(diags []diagnostic.Diagnostic, level diagnostic.Level) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range diags {
		if d.Level == level {
			out = append(out, d)
		}
	}
	return out
}
