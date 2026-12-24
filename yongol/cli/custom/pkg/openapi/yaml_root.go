//ff:func feature=openapi type=parser control=sequence
//ff:what yamlRoot — 원문을 yaml.Node로 읽어 문서의 최상위 노드를 준다(못 읽으면 nil)
package openapi

import "gopkg.in/yaml.v3"

// yamlRoot parses data into a node tree and returns the top node of the
// first document, or nil when data is not valid YAML or is empty. It is
// used only to place load errors, which kin-openapi reports without
// positions.
func yamlRoot(data []byte) *yaml.Node {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return nil
	}
	return doc.Content[0]
}
