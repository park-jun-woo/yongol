//ff:func feature=generate type=util control=iteration dimension=1
//ff:what httpApps — OpenAPI 계약이 있는 app만 추린다
package generate

// httpApps returns the apps of apps with an OpenAPI document: each gets a
// route group of the HTTP server.
func httpApps(apps []backendApp) []backendApp {
	var out []backendApp
	for _, a := range apps {
		if a.hasAPI() {
			out = append(out, a)
		}
	}
	return out
}
