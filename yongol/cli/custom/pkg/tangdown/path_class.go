//ff:func feature=tangdown type=util control=selection
//ff:what pathClass — 참조 논리 경로를 Go 패키지(tangstd/·tangdown/·backend.module 아래)·yongol 내장·자원 문서 패키지(..)·사용자 코드(internal/<경로>)·잘못된 것으로 가른다
package tangdown

import "strings"

// Reference path classes.
const (
	classGo     = "go"     // a host Go package: tangstd/<pkg>, tangdown/<pkg> or a path under backend.module
	classYongol = "yongol" // a known yongol built-in package
	classDoc    = "doc"    // the services package "..": every resource document
	classUser   = "user"   // a user code package "internal/<path>" (specs/internal, tangdown pkg/custom)
	classBad    = "bad"    // none of the above
)

// pathClass classifies a See path (GRAMMAR.md, YGV-020). See paths are
// language-neutral logical paths: tangstd/<pkg> and tangdown/<pkg> are the
// built-in prefixes, a non-domain path is relative to the project root, the
// backend module (manifest backend.module). A domain-qualified Go package uses classGo.
// A flow document in services/<feature> references the
// resource documents as the TANGDOWN package of its parent directory, "..",
// never one file. internal/ is the user code under specs/internal (tangdown
// pkg/custom), checked before the Go class: internal/ alone or with a bad
// step is no path.
func pathClass(p string) string {
	switch {
	case p == pathModel, p == PathServe, p == PathAsync, p == PathAPIKey, p == PathOIDC, p == PathMFA:
		return classYongol
	case p == pathServices || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "./"):
		return classDoc
	case strings.HasPrefix(p, "internal/"):
		if internalPathPattern.MatchString(p) {
			return classUser
		}
		return classBad
	case strings.HasPrefix(p, "yongol/"), strings.HasPrefix(p, "/"):
		return classBad
	case strings.Contains(p, "/") && !strings.ContainsAny(p, " \t\\"):
		return classGo
	default:
		return classBad
	}
}
