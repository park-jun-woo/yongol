//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what schemaTypes — 번들된 스키마의 type을 목록으로. 적지 않았으면 nil
package asyncapi

func schemaTypes(schema map[string]any) []string {
	if one, ok := schema["type"].(string); ok {
		return []string{one}
	}
	list, _ := schema["type"].([]any)
	var out []string
	for _, t := range list {
		name, _ := t.(string)
		out = append(out, name)
	}
	return out
}
