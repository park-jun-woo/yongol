//ff:type feature=generate type=model
//ff:what subscribeData — 구독 하나(토픽, 처리기 handle Go 이름, app 접두사를 붙인 Server 메서드 이름): main의 queue.Subscribe 등록과 처리기 파일을 채운다
package generate

// subscribeData is one features topic subscription of an app: the topic,
// the Go name of its handle (the key of the app's flows) and the Server
// method that handles it, Method = the app's Go package name with its
// first letter upper-cased + Handle (admin, OnPaid → AdminOnPaid), so the
// same handle in two apps does not collide.
type subscribeData struct {
	Topic  string
	Handle string
	Method string
}
