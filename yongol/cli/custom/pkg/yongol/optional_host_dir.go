//ff:func feature=orchestrator type=util control=iteration dimension=1
//ff:what optionalHostDir — 엔진 소스의 상위 폴더 옆에 있는 tangine/<이름>/go 로컬 체크아웃을 찾고, 없으면 ""
package yongol

import (
	"os"
	"path/filepath"
	"runtime"
)

// optionalHostDir walks up from the engine source compiled into this binary
// to the nearest directory holding tangine/<name>/go/go.mod. The engine is
// compiled from custom/pkg or from the generated backend, so its depth below
// the checkouts varies. It returns "" when there is no such checkout or the
// source path is not absolute (a -trimpath build).
func optionalHostDir(name string) string {
	_, src, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(src) {
		return ""
	}
	for dir := filepath.Dir(src); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		root := filepath.Join(dir, "tangine", name, "go")
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			return root
		}
	}
	return ""
}
