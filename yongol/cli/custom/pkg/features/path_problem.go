//ff:func feature=features type=util control=iteration dimension=1
//ff:what pathProblem — op path가 "METHOD /경로" 꼴이 아닌 까닭(맞으면 ""): 메서드, 앞 "/", 조각, 경로 변수 중복
package features

import (
	"slices"
	"strings"
)

var methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// pathProblem says why p is not "<METHOD> /<route>", or "" when it is.
// METHOD is one of methods in upper case; the route starts with "/", has
// no empty segment (no "//"; one trailing "/" makes none), each segment
// passes segmentProblem, and no path variable repeats.
func pathProblem(p string) string {
	method, route, ok := SplitPath(p)
	if !ok {
		return "must be a method and a route separated by one space"
	}
	if !slices.Contains(methods, method) {
		return "method " + method + " must be one of " + strings.Join(methods, ", ") + " (upper case)"
	}
	if !strings.HasPrefix(route, "/") {
		return "route must start with /"
	}
	if route == "/" {
		return ""
	}
	vars := map[string]bool{}
	for _, seg := range strings.Split(strings.TrimSuffix(route[1:], "/"), "/") {
		if msg := segmentProblem(seg, vars); msg != "" {
			return msg
		}
	}
	return ""
}
