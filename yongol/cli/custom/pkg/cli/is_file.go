//ff:func feature=cli type=util control=sequence
//ff:what isFile — 폴더 안의 이름이 일반 파일인지
package cli

import (
	"os"
	"path/filepath"
)

// isFile reports whether dir/name exists and is a regular file.
func isFile(dir, name string) bool {
	info, err := os.Stat(filepath.Join(dir, name))
	return err == nil && info.Mode().IsRegular()
}
