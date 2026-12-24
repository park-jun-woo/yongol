//ff:type feature=generate type=model
//ff:what handlerData — templates/handler.go.tmpl의 처리기 하나(모듈, Server 메서드 이름, handle, 토픽, 흐름: 문서가 없으면 nil)
package generate

// handlerData fills templates/handler.go.tmpl for one topic subscription:
// the Server method Name (subscribeData.Method), the handle its document
// is named after, the topic and its flow (nil when no handler document
// exists).
type handlerData struct {
	Module string
	Name   string
	Handle string
	Topic  string
	Flow   *flowRef
}
