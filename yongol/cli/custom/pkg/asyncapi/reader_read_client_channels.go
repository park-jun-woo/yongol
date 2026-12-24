//ff:func feature=asyncapi type=parser control=iteration dimension=2
//ff:what reader.readClientChannels — 클라이언트 선언의 채널과 메시지 키를 읽고 채널의 servers가 최상위 servers를 가리키는지 본다
package asyncapi

import "fmt"

func (r *reader) readClientChannels() {
	for _, e := range entries(find(r.root, "channels").val) {
		body := r.follow(e.val)
		address := find(body, "address").val
		ch := &Channel{Key: e.key.Value, Address: text(address), Pos: r.pos(e.key), AddressPos: r.pos(or(address, e.key))}
		for _, m := range entries(find(body, "messages").val) {
			ch.Messages = append(ch.Messages, &Message{Key: m.key.Value, Pos: r.pos(m.key)})
		}
		for _, s := range items(find(body, "servers").val) {
			if key, ok := refUnder(s, "servers"); !ok || find(find(r.root, "servers").val, key).val == nil {
				r.report(CodeRef, find(s, "$ref").val, fmt.Sprintf("channel %q: servers must point to the root servers (#/servers/<name>)", ch.Key), "")
			}
		}
		r.doc.Channels = append(r.doc.Channels, ch)
	}
}
