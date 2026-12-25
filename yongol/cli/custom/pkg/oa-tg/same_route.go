//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what sameRoute — 페이지 경로와 OpenAPI 경로가 마디마다 같은지(:id와 {id}는 이름이 같아야 하고 마지막 슬래시도 구분한다)
package oatg

import "strings"

// sameRoute reports whether the STML page route page and the OpenAPI path
// api are the same path, segment by segment: a literal segment equals the
// same literal, :name equals {name} only. A trailing slash counts.
func sameRoute(page, api string) bool {
	ps, as := strings.Split(page, "/"), strings.Split(api, "/")
	if len(ps) != len(as) {
		return false
	}
	for i, p := range ps {
		name, param := strings.CutPrefix(p, ":")
		if param && as[i] != "{"+name+"}" {
			return false
		}
		if !param && (as[i] != p || strings.ContainsAny(p, "{}")) {
			return false
		}
	}
	return true
}
