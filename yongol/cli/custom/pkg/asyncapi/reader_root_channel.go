//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.rootChannel — 참조가 가리키는 최상위 채널. 다른 곳을 가리키거나 없으면 AAV-002와 nil
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) rootChannel(n *yaml.Node) *Channel {
	key, ok := refUnder(n, "channels")
	for _, ch := range r.doc.Channels {
		if ok && ch.Key == key {
			return ch
		}
	}
	ref := find(n, "$ref").val
	r.report(CodeRef, ref, fmt.Sprintf("channel $ref %q must point to a root channel (#/channels/<name>) of this document", text(ref)), "")
	return nil
}
