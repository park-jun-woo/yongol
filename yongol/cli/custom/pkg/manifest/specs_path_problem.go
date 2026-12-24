//ff:func feature=manifest type=util control=sequence
//ff:what specsPathProblem — manifest 경로가 specs 안의 깨끗한 상대 경로가 아닌 까닭(없으면 "")
package manifest

import (
	"path"
	"strings"
)

// specsPathProblem says why p is not a clean slash-separated path inside
// the specs root, or "" when it is. Every file the manifest names is part
// of the SSOT, so URLs are refused too.
func specsPathProblem(p string) string {
	if isURL(p) {
		return "is a URL; put the file in the specs folder and give its relative path"
	}
	if strings.Contains(p, "\\") {
		return "uses a backslash; separate folders with /"
	}
	if path.IsAbs(p) || (len(p) > 1 && p[1] == ':') {
		return "is absolute; give a path relative to the specs folder"
	}
	c := path.Clean(p)
	if c == ".." || strings.HasPrefix(c, "../") {
		return "leaves the specs folder"
	}
	if c != p {
		return "is not clean; write " + quote(c)
	}
	return ""
}
