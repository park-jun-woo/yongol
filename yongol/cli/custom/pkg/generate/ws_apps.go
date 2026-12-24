//ff:func feature=generate type=util control=iteration dimension=1
//ff:what wsApps — WebSocket 서버인 app만 추린다
package generate

// wsApps returns the apps of apps that are WebSocket servers
// (hasMessages): each gets its channels on the WebSocket listener.
func wsApps(apps []backendApp) []backendApp {
	var out []backendApp
	for _, a := range apps {
		if a.hasMessages() {
			out = append(out, a)
		}
	}
	return out
}
