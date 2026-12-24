//ff:func feature=cli type=command control=sequence
//ff:what checkTangdownApp — app 폴더의 services를 그 위 specs manifest의 backend.tangdown 언어로 검사한다(언어가 없으면 manifest 진단만)
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkTangdownApp checks the services of the app folder app in the language
// of the specs manifest above it (tangdownLocale), keeping only the
// diagnostics of only when it is not "".
func checkTangdownApp(app, only string) []diagnostic.Diagnostic {
	locale, diags := tangdownLocale(filepath.Dir(app))
	if locale == "" {
		return diags
	}
	if ds, ok := checkExtension(app, yongol.KindTANGDOWN, only); ok {
		return ds
	}
	return checkTangdownSet(app, locale, only)
}
