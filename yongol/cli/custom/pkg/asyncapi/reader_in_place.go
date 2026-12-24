//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.inPlace — 제자리에 적어야 하는 객체를 $ref로 적으면 AAV-002와 false
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) inPlace(n *yaml.Node, what string) bool {
	ref := find(n, "$ref").val
	if ref == nil {
		return true
	}
	r.report(CodeRef, ref, fmt.Sprintf("%s must be written in place, not as a $ref", what), "")
	return false
}
