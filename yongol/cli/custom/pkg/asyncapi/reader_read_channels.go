//ff:func feature=asyncapi type=parser control=iteration dimension=2
//ff:what reader.readChannels — 서버 문서의 채널: 부분집합 키, 주소(AAV-007), 메시지
package asyncapi

import "fmt"

func (r *reader) readChannels() {
	taken := map[string]string{}
	for _, e := range entries(find(r.root, "channels").val) {
		if !r.inPlace(e.val, "a channel") {
			continue
		}
		r.checkFields(e.val, "channel")
		address := or(find(e.val, "address").val, e.key)
		ch := &Channel{Key: e.key.Value, Address: text(find(e.val, "address").val), Pos: r.pos(e.key), AddressPos: r.pos(address)}
		r.doc.Channels = append(r.doc.Channels, ch)
		if problem := addressProblem(ch.Address); problem != "" {
			r.report(CodeAddress, address, fmt.Sprintf("channel %q: %s", ch.Key, problem), "Write a fixed path such as /ws")
		} else if first, ok := taken[ch.Address]; ok {
			r.report(CodeAddress, address, fmt.Sprintf("channels %q and %q have the same address %s", first, ch.Key, ch.Address), "Put the messages of one connection in one channel")
		}
		taken[ch.Address] = ch.Key
		for _, m := range entries(find(e.val, "messages").val) {
			r.readChannelMessage(ch, m)
		}
	}
}
