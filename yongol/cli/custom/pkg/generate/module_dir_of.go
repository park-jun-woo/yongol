//ff:func feature=generate type=util control=iteration dimension=1
//ff:what moduleDirOf — 소스 파일 경로에서 위로 올라가 go.mod가 있는 가장 가까운 폴더, 없으면 ""
package generate

import (
	"os"
	"path/filepath"
)

// moduleDirOf walks up from the directory of file to the nearest directory
// holding a go.mod and returns it, or "" when there is none on disk.
func moduleDirOf(file string) string {
	for dir := filepath.Dir(file); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
	}
	return ""
}
