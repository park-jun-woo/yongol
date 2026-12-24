//ff:func feature=generate type=accessor control=sequence
//ff:what backendApp.hasMessages — app에 ws·wss 서버를 선언한 AsyncAPI 문서가 있는지
package generate

// hasMessages reports whether a is a WebSocket server: its AsyncAPI
// document declares a ws or wss server, not an outside broker.
func (a backendApp) hasMessages() bool {
	return a.App.AsyncAPI != nil && a.App.AsyncAPI.IsServer()
}
