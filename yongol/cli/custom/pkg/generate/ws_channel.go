//ff:type feature=generate type=model
//ff:what wsChannel — WebSocket 접속 경로 하나(채널 주소, route_prefix를 붙인 경로, 받는 오퍼레이션, 모든 오퍼레이션 이름 Go 식)
package generate

// wsChannel is one path of the WebSocket listener: the channel address, the
// path with the app's route prefix, the operations whose messages it takes
// and the Go expression of the names of all its operations.
type wsChannel struct {
	Address    string
	Path       string
	Receives   []wsReceive
	Operations string
}
