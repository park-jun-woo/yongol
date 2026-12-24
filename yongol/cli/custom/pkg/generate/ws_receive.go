//ff:type feature=generate type=model
//ff:what wsReceive — 메시지를 받는 오퍼레이션 하나와 그것을 실행하는 internal/service.Server의 메서드
package generate

// wsReceive is a receive operation and the method of internal/service.Server
// that runs it.
type wsReceive struct {
	Name   string
	Method string
}
