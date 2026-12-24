//ff:func feature=generate type=util control=iteration dimension=1
//ff:what messageApps — 메시지 코드를 생성할 app(ws·wss의 서버와 클라이언트)만 추린다
package generate

// messageApps returns the apps of apps whose AsyncAPI document code is
// generated from, servers and clients alike.
func messageApps(apps []backendApp) []backendApp {
	var out []backendApp
	for _, a := range apps {
		if a.App.AsyncAPI.HasMessages() {
			out = append(out, a)
		}
	}
	return out
}
