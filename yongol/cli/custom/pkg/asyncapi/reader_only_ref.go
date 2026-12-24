//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.onlyRef — $ref 옆의 키는 명세상 무시되므로 키마다 AAV-002
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// onlyRef reports the keys written next to $ref. A Reference Object ignores
// them, so the author would lose them without notice.
func (r *reader) onlyRef(n *yaml.Node) {
	for _, e := range entries(n) {
		if e.key.Value != "$ref" {
			r.report(CodeRef, e.key, fmt.Sprintf("key %q next to $ref is ignored by AsyncAPI", e.key.Value), "Move it into the definition the $ref points to")
		}
	}
}
