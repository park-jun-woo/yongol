//ff:func feature=orchestrator type=util control=sequence
//ff:what dialsAsync — 업무가 yongol/async를 클라이언트로 쓰는지: Frames를 부른다. send do만 부르는 것은 선언을 빠뜨린 서버와 가를 수 없어 세지 않는다
package yongol

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// dialsAsync reports whether a flow of services takes the frames of a
// WebSocket client. Only a client has Frames; a call of a send alone may be
// that of a server whose asyncapi was forgotten in backend.controller, and
// a document nothing refers to is there to be read.
func dialsAsync(services *tangdown.Set) bool {
	return services != nil && len(services.FramingOps()) > 0
}
