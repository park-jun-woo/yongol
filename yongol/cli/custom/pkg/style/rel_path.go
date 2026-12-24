//ff:func feature=style type=util control=sequence
//ff:what relPath — 앱 폴더 기준 상대 경로(밖이거나 구할 수 없으면 파일 이름만)
package style

import (
	"path/filepath"
	"strings"
)

// relPath returns file relative to dir, or the base name when file is not
// inside dir.
func relPath(dir, file string) string {
	rel, err := filepath.Rel(dir, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.Base(file)
	}
	return rel
}
