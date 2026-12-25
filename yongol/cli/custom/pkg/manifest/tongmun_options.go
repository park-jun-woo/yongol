//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what tongmunOptions — manifest에 적힌 인증 옵션의 키 경로: backend.auth 바로 아래 키, frontend.auth, app의 auth_mode·roles(값이 비어도 적은 것이다)
package manifest

import "strings"

// tongmunOptions lists the written key paths that configure authentication,
// sorted: each key right under backend.auth, frontend.auth, and auth_mode
// and roles of every app block. An empty or null value counts as written.
func tongmunOptions(in *input) []string {
	var out []string
	for _, path := range sortedKeys(in.keys) {
		name, ok := strings.CutPrefix(path, "backend.auth.")
		if ok && !strings.ContainsAny(name, ".[") || path == "frontend.auth" {
			out = append(out, path)
		}
	}
	for _, app := range sortedKeys(in.m.Apps) {
		for _, path := range []string{app + ".auth_mode", app + ".roles"} {
			if in.written(path) {
				out = append(out, path)
			}
		}
	}
	return out
}
