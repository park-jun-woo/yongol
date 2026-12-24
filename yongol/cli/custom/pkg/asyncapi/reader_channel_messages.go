//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.channelMessages — 목록의 참조마다 그 채널의 메시지. components나 다른 채널을 가리키면 AAV-002
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// channelMessages resolves the messages list of an operation or a reply.
// The specification wants each item to point into the channel the operation
// names, never into components. A nil channel was reported already.
func (r *reader) channelMessages(list *yaml.Node, ch *Channel) []*Message {
	if ch == nil {
		return nil
	}
	var out []*Message
	for _, item := range items(list) {
		key, ok := refUnder(item, "channels", ch.Key, "messages")
		m := ch.message(key)
		if !ok || m == nil {
			ref := find(item, "$ref").val
			r.report(CodeRef, ref, fmt.Sprintf("message $ref %q must point to a message of the operation's channel", text(ref)), fmt.Sprintf("Write #/channels/%s/messages/<key>", ch.Key))
			continue
		}
		out = append(out, m)
	}
	return out
}
