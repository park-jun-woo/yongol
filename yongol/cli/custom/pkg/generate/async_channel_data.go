//ff:type feature=generate type=model
//ff:what asyncChannelData — 채널 하나의 생성 값: 주소, receive 오퍼레이션, send 이름, 거절 메시지
package generate

// asyncChannelData is one async.Channel of the generated app package.
type asyncChannelData struct {
	Address    string
	Operations []asyncOperationData
	Sends      []string          // names of the channel's send operations
	Error      *asyncMessageData // nil without x-yongol-error
}
