//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readCorrelationID — location은 $message.payload#/<속성> 꼴만(AAV-013). 없으면 nil
package asyncapi

import (
	"fmt"
	"regexp"

	"gopkg.in/yaml.v3"
)

var payloadProperty = regexp.MustCompile(`^\$message\.payload#/([^/]+)$`)

func (r *reader) readCorrelationID(n *yaml.Node) *CorrelationID {
	if n == nil || !r.inPlace(n, "a correlationId") {
		return nil
	}
	r.checkFields(n, "correlationId")
	location := find(n, "location").val
	m := payloadProperty.FindStringSubmatch(location.Value)
	if m == nil {
		r.report(CodeCorrelation, location, fmt.Sprintf("correlationId location %q is not supported", location.Value), "Point to a top-level payload property: $message.payload#/<property>")
		return nil
	}
	return &CorrelationID{Property: unescape(m[1]), Pos: r.pos(location), node: location}
}
