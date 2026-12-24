//ff:func feature=cli type=util control=sequence
//ff:what stmlSite — STML 파일 하나가 속한 프런트엔드 폴더(layouts/·components/ 안이면 그 위)와 그 파일의 정리된 경로
package cli

import (
	"path/filepath"
)

// stmlSite returns the frontend directory of the STML file at path (the
// parent of layouts/ for a layout, of components/ for a component
// contract) and the cleaned path itself.
func stmlSite(path string) (dir, file string) {
	file = filepath.Clean(path)
	dir = filepath.Dir(file)
	if base := filepath.Base(dir); base == "layouts" || base == "components" {
		dir = filepath.Dir(dir)
	}
	return dir, file
}
