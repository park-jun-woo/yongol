//ff:func feature=features type=util control=selection
//ff:what segmentProblem — 경로 조각 하나가 잘못된 까닭(맞으면 ""): 빈 조각, "."/"..", 경로 변수 {이름} 꼴·중복, 쓸 수 없는 글자
package features

import (
	"regexp"
	"strings"
)

var (
	rePathVar     = regexp.MustCompile(`^\{[A-Za-z_][A-Za-z0-9_]*\}$`)
	rePathLiteral = regexp.MustCompile(`^[A-Za-z0-9._~!$&'()*+,;=:@-]+$`)
)

// segmentProblem says why one route segment is invalid, or "" when it is
// valid. A segment is either a path variable "{name}" (name an identifier,
// not used before in the route, recorded in vars) or literal URL path
// characters without "{", "}", "%", "?", "#" or spaces. "." and ".." are
// rejected: the route must not walk directories.
func segmentProblem(seg string, vars map[string]bool) string {
	switch {
	case seg == "":
		return "route has an empty segment (// or a trailing /)"
	case seg == "." || seg == "..":
		return "route segment " + seg + " is not allowed"
	case rePathVar.MatchString(seg):
		name := strings.Trim(seg, "{}")
		if vars[name] {
			return "path variable {" + name + "} appears twice"
		}
		vars[name] = true
		return ""
	case strings.ContainsAny(seg, "{}"):
		return "route segment " + seg + " must be a whole path variable {name} with an identifier name"
	case !rePathLiteral.MatchString(seg):
		return "route segment " + seg + " has characters not allowed in a path"
	}
	return ""
}
