//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkContentType — 내용 형식은 application/json만. 적지 않으면 그것으로 본다(AAV-004)
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) checkContentType(n *yaml.Node) {
	if n != nil && text(n) != "application/json" {
		r.report(CodeUnsupported, n, fmt.Sprintf("content type %q is not supported", n.Value), "A frame is one JSON object: write application/json or leave the key out")
	}
}
