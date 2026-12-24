//ff:func feature=asyncapi type=util control=sequence
//ff:what reader.component — 스키마 $ref가 가리키는 components.schemas의 스키마. 다른 곳이거나 없으면 nil
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) component(n *yaml.Node) *yaml.Node {
	name, ok := refUnder(n, "components", "schemas")
	if !ok {
		return nil
	}
	return find(find(find(r.root, "components").val, "schemas").val, name).val
}
