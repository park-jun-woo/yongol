//ff:func feature=style type=parser control=iteration dimension=1
//ff:what strays — 읽지 않는 디자인 파일을 알린다(후보 위치의 앱 시트 아닌 style.css는 CSP-010, frontend 폴더들의 DESIGN.md는 CSL-001)
package style

import (
	"path/filepath"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// strays reports design files nothing reads: a style.css in a candidate
// place (the app folder, frontend/, a layout.Frontends directory) that is
// not the app's sheet (check), and a legacy DESIGN.md in frontend/ or a
// layout.Frontends directory (lint).
func strays(appDir string, layout Layout) []diagnostic.Diagnostic {
	read := map[string]bool{layout.sharedPath(appDir): true}
	dirs := map[string]bool{".": false, "frontend": true}
	for _, dir := range layout.Frontends {
		dirs[filepath.Clean(dir)] = true
	}
	var diags []diagnostic.Diagnostic
	for _, dir := range sortedKeys(dirs) {
		diags = append(diags, strayFiles(filepath.Join(appDir, dir), dirs[dir], read)...)
	}
	return diags
}
