//ff:func feature=generate type=util control=iteration dimension=1
//ff:what clientApps — 바깥 WebSocket 서버의 클라이언트인 app만 추린다
package generate

// clientApps returns the apps of apps that are WebSocket clients (dials).
func clientApps(apps []backendApp) []backendApp {
	var out []backendApp
	for _, a := range apps {
		if a.dials() {
			out = append(out, a)
		}
	}
	return out
}
