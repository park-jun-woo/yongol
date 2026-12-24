//ff:func feature=orchestrator type=parser control=sequence
//ff:what parseStyle — app 폴더의 style.css를 읽는다(프런트엔드가 켜졌을 때만 부른다)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseStyle reads the app's sheet <appDir>/style.css with style.ParseDir,
// scanning <appDir>/frontend for sheets nothing reads, as `yongl style
// check <specs>` does for each app.
func parseStyle(appDir string) (*style.Set, []diagnostic.Diagnostic) {
	return style.ParseDir(appDir, style.Layout{Shared: manifest.AppStyle, Frontends: []string{manifest.AppFrontendDir}})
}
