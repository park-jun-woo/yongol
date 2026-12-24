//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what propertyKeyed — 스키마의 properties 가운데 맥락 키(kebab)가 key인 것의 스키마. 없거나 둘 이상이면 nil
package asyncapi

func propertyKeyed(schema map[string]any, key string) any {
	properties, _ := schema["properties"].(map[string]any)
	var found []any
	for name, p := range properties {
		if kebab(name) == key {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		return nil
	}
	return found[0]
}
