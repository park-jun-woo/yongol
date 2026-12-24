//ff:func feature=generate type=util control=sequence
//ff:what localDir — 모듈 폴더가 모듈 캐시(path@version 이름)면 "", 아니면 그 폴더
package generate

import (
	"path/filepath"
	"strings"
)

// localDir is dir, or "" when dir is "" or a module cache directory
// (path@version).
func localDir(dir string) string {
	if strings.Contains(filepath.Base(dir), "@") {
		return ""
	}
	return dir
}
