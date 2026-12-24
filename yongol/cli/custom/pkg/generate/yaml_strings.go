//ff:func feature=generate type=util control=iteration dimension=1
//ff:what yamlStrings — YAML 값이 문자열 하나면 그것 하나, 목록이면 문자열 항목들(sqlc.yaml schema·queries)
package generate

import "gopkg.in/yaml.v3"

// yamlStrings returns a scalar node as one string and a sequence node as
// its scalar items: sqlc.yaml accepts both for schema and queries.
func yamlStrings(n yaml.Node) []string {
	if n.Kind == yaml.ScalarNode {
		return []string{n.Value}
	}
	var out []string
	for _, item := range n.Content {
		if item.Kind == yaml.ScalarNode {
			out = append(out, item.Value)
		}
	}
	return out
}
