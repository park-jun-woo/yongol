//ff:func feature=cli type=util control=sequence
//ff:what appFolder — 경로가 든 app 폴더(manifest.yaml이 있는 가장 가까운 위 폴더 specs의 바로 아래 폴더). 없으면 ""
package cli

import (
	"path/filepath"
	"strings"
)

// appFolder returns the app folder specs/<app> that path lies in: specs
// is the nearest directory above path holding manifest.yaml (specsRoot),
// and the app folder is its child on the way to path. It is "" when there
// is no specs directory or path lies directly in it.
func appFolder(path string) string {
	specs := specsRoot(path)
	if specs == "" {
		return ""
	}
	rel, err := filepath.Rel(specs, filepath.Clean(path))
	first, _, nested := strings.Cut(filepath.ToSlash(rel), "/")
	if err != nil || !nested || first == ".." {
		return ""
	}
	return filepath.Join(specs, first)
}
