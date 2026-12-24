//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readYAML — YAML 문서 하나를 읽고 엄격 규칙을 본다. 문법 오류는 AAP-002, 둘째 문서는 AAP-003
package asyncapi

import (
	"bytes"
	"errors"
	"io"

	"gopkg.in/yaml.v3"
)

func (r *reader) readYAML() {
	dec := yaml.NewDecoder(bytes.NewReader(r.data))
	for {
		var n yaml.Node
		err := dec.Decode(&n)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			r.report(CodeSyntax, &yaml.Node{Line: errorLine(err)}, err.Error(), "")
			return
		}
		if r.root != nil {
			r.report(CodeMultiDoc, &n, "the file must hold one YAML document; this one would be ignored", "")
			continue
		}
		r.root = n.Content[0]
	}
	r.strict(r.root)
}
