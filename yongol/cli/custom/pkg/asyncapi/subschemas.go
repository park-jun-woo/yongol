//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what subschemas — 키워드 하나의 값 바로 아래에 있는 스키마 노드들
package asyncapi

func subschemas(e entry) []entry {
	kind := schemaKeywords[e.key.Value]
	if kind == mapKeyword {
		return entries(e.val)
	}
	if kind != schemaKeyword {
		return nil
	}
	list := items(e.val)
	if list == nil {
		return []entry{e}
	}
	out := make([]entry, 0, len(list))
	for _, item := range list {
		out = append(out, entry{e.key, item})
	}
	return out
}
