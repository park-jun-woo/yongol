//ff:func feature=cli type=parser control=sequence
//ff:what styleSet — app 폴더면 그 style.css를(frontend/ 안의 읽히지 않는 시트도 찾는다), 파일이면 그 시트 하나를 app 시트로 읽는다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// styleSet reads the sheet of an app folder with style.ParseDir (the
// app's own style.css, scanning its frontend/ for sheets nothing reads),
// or one file as the sheet of a set.
func styleSet(path string, isDir bool) (*style.Set, []diagnostic.Diagnostic) {
	if isDir {
		return style.ParseDir(path, style.Layout{Shared: manifest.AppStyle, Frontends: []string{manifest.AppFrontendDir}})
	}
	sheet, diags := style.ParseFile(path)
	return &style.Set{Dir: filepath.Dir(path), Shared: sheet}, diags
}
