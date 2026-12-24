//ff:func feature=cli type=util control=sequence
//ff:what realPath — 있는 경로를 심볼릭 링크를 푼 절대 경로로
package cli

import "path/filepath"

// realPath returns the absolute form of the existing path p with every
// symbolic link resolved, so two spellings of one folder compare equal.
func realPath(p string) (string, error) {
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	return filepath.Abs(r)
}
