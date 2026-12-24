//ff:func feature=generate type=accessor control=sequence
//ff:what backendApp.dials — app에 바깥 ws·wss 서버의 클라이언트 계약이 있는지
package generate

// dials reports whether a is a WebSocket client: its AsyncAPI document
// declares a ws or wss server it connects to.
func (a backendApp) dials() bool {
	return a.App.AsyncAPI != nil && a.App.AsyncAPI.IsSocketClient()
}
