//ff:func feature=generate type=parser control=iteration dimension=1
//ff:what markHTMLNode — 노드 아래의 HTML 문자열 스키마에 x-go-type: string을 더한다(예시·기본값·확장 같은 자료는 보지 않는다)
package generate

import "gopkg.in/yaml.v3"

// markHTMLNode adds x-go-type: string to the text/html string schemas at
// and below n and reports whether it added any. names tells that the keys
// of n are names the author chose (see schemaChild).
func markHTMLNode(n *yaml.Node, names bool) (bool, error) {
	if n.Kind == yaml.AliasNode {
		return markHTMLNode(n.Alias, names)
	}
	changed := false
	if n.Kind == yaml.MappingNode && !names {
		add, err := isHTMLString(n)
		if err != nil {
			return false, err
		}
		if add {
			n.Content = append(n.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x-go-type"},
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "string"})
		}
		changed = add
	}
	for i, c := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			continue
		}
		data, below := false, false
		if n.Kind == yaml.MappingNode && !names {
			data, below = schemaChild(n.Content[i-1].Value)
		}
		if data {
			continue
		}
		got, err := markHTMLNode(c, below)
		if err != nil {
			return false, err
		}
		changed = changed || got
	}
	return changed, nil
}
