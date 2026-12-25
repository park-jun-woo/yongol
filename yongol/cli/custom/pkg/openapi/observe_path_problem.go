//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what observePathProblem — 관측 경로가 정적 경로가 아닌 까닭(맞으면 ""): 앞 "/", 쓸 수 없는 글자, "//", "."·".." 조각
package openapi

import (
	"regexp"
	"strings"
)

// reObservePath is a leading "/" and then ASCII letters, digits, - _ . ~ /.
var reObservePath = regexp.MustCompile(`^/[A-Za-z0-9_.~/-]*$`)

// observePathProblem says why p is not a static route of x-yongol-observe,
// or "" when it is. The route is matched exactly, a trailing "/" included,
// so it has no variable, wildcard or percent escape.
func observePathProblem(p string) string {
	if !strings.HasPrefix(p, "/") {
		return "path must start with /"
	}
	if !reObservePath.MatchString(p) {
		return "path " + p + " may hold only ASCII letters, digits and - _ . ~ / (no variable, wildcard or percent escape)"
	}
	if strings.Contains(p, "//") {
		return "path " + p + " has an empty segment (//)"
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "." || seg == ".." {
			return "path " + p + " has the segment " + seg
		}
	}
	return ""
}
