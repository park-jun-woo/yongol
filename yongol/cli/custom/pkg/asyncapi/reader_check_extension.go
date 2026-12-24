//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkExtension — x-yongol* 키는 채널의 x-yongol-error 하나뿐이다(AAV-005)
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) checkExtension(key *yaml.Node, kind string) {
	if key.Value != errorKey {
		r.report(CodeExtension, key, fmt.Sprintf("unknown extension %q", key.Value), "The only yongol extension is "+errorKey+", on a channel")
		return
	}
	if kind != "channel" {
		r.report(CodeExtension, key, fmt.Sprintf("extension %q belongs on a channel, not in the %s object", key.Value, kind), "")
	}
}
