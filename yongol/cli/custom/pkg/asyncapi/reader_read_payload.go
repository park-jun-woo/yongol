//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.readPayload — payload의 원문·완결된 스키마·속성을 채우고 객체인지, 컴파일되는지(AAV-010) 본다
package asyncapi

import (
	"bytes"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func (r *reader) readPayload(m *Message) {
	p := m.Payload
	p.root = r.target(p.node)
	if kind := find(p.root, "type").val; text(kind) != "object" {
		r.report(CodePayload, or(kind, p.node), fmt.Sprintf("payload of message %q must be type: object", m.Key), "A frame is one JSON object: write type: object at the top of the payload")
		return
	}
	p.Source, p.Schema = encode(toJSON(p.node)), r.bundle(p.root)
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(p.Schema))
	if err == nil {
		_, err = compile("payload.json", doc)
	}
	if err != nil {
		r.report(CodePayload, p.node, fmt.Sprintf("payload of message %q is not a usable JSON Schema draft-07: %v", m.Key, err), "")
	}
	r.readProperties(m)
	r.checkRequired(m)
	r.checkCorrelationProperty(m)
}
