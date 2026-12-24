//ff:func feature=cli type=util control=iteration dimension=1
//ff:what countLevels — 진단을 수준별로 센다(check, lint)
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// countLevels counts the check-level and the lint-level diagnostics.
func countLevels(diags []diagnostic.Diagnostic) (check, lint int) {
	for _, d := range diags {
		if d.Level == diagnostic.LevelCheck {
			check++
		} else {
			lint++
		}
	}
	return check, lint
}
