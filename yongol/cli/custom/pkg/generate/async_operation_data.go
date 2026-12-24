//ff:type feature=generate type=model
//ff:what asyncOperationData — 오퍼레이션 하나의 생성 값: 이름, 메시지, 프레임을 가르는 const 속성(JSON 객체), 답
package generate

// asyncOperationData is one operation of the generated app package.
// Signature and Reply belong to receive operations.
type asyncOperationData struct {
	Name      string
	Message   asyncMessageData
	Signature string
	Reply     *asyncMessageData // nil without reply
}
