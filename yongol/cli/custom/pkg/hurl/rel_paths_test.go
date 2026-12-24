//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what relPaths — 파싱한 파일들의 경로를 dir 기준 상대 경로로(순서 유지)
package hurl

import (
	"path/filepath"
)

// relPaths returns the paths of files relative to dir, in order.
func relPaths(dir string, files []File) []string {
	var names []string
	for _, f := range files {
		rel, _ := filepath.Rel(dir, f.Path)
		names = append(names, rel)
	}
	return names
}
