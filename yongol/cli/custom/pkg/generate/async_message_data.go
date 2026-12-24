//ff:type feature=generate type=model
//ff:what asyncMessageData — async.NewMessage의 인자: 메시지 키, correlation 속성, const 속성(JSON 객체), payload 스키마(JSON)
package generate

// asyncMessageData holds the arguments of async.NewMessage.
type asyncMessageData struct {
	Name, Correlation, Consts, Schema string
}
