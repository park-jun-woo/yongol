//ff:func feature=asyncapi type=util control=sequence
//ff:what allowed — 용골이 그 종류의 객체에서 읽는 키인가
package asyncapi

import "slices"

func allowed(kind, key string) bool {
	if kind == "schema" {
		_, ok := schemaKeywords[key]
		return ok
	}
	return slices.Contains(fields[kind], key)
}
