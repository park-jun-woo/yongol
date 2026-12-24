//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what testsDir — Hurl 파일 경로 가운데 가장 얕은 것의 폴더(tests 폴더 바로 아래 파일이 있으면 tests 폴더)
package huoa

import (
	"path/filepath"
	"strings"
)

// testsDir returns the directory of the shallowest path (fewest
// separators, the first of equals): the tests directory itself when a
// file sits right under it. No path gives "".
func testsDir(paths []string) string {
	best, depth := "", -1
	for _, p := range paths {
		d := strings.Count(filepath.ToSlash(p), "/")
		if depth < 0 || d < depth {
			best, depth = filepath.Dir(p), d
		}
	}
	return best
}
