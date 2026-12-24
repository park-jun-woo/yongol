//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what contextForm — JSON 값을 견주기 좋은 꼴로: 수는 한 가지 표기(plain), 객체 키는 kebab, 안쪽까지
package asyncapi

func contextForm(v any) any {
	object, isObject := v.(map[string]any)
	list, isList := v.([]any)
	if !isObject && !isList {
		return plain(v)
	}
	keyed, items := map[string]any{}, make([]any, 0, len(list))
	for k, e := range object {
		keyed[kebab(k)] = contextForm(e)
	}
	for _, e := range list {
		items = append(items, contextForm(e))
	}
	if isObject {
		return keyed
	}
	return items
}
