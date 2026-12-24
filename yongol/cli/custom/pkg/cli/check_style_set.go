//ff:func feature=cli type=command control=sequence
//ff:what checkStyleSet — 시트 하나(파일 또는 app 폴더)를 파싱해(styleSet) 파싱되면 Check와 Build
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkStyleSet parses the sheet (styleSet), then runs Check and Build.
// Build verifies the @apply utilities with the Tailwind CLI of
// opt.Tailwind; without one it reports what the package reports (CSL-007).
func checkStyleSet(path string, isDir bool, opt checkOptions) []diagnostic.Diagnostic {
	set, diags := styleSet(path, isDir)
	return inspectSource(diags, func() []diagnostic.Diagnostic {
		checks := style.Check(set)
		return append(checks, style.Build(set, style.Tailwind{CLI: opt.Tailwind})...)
	})
}
