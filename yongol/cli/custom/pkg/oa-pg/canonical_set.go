//ff:func feature=oapg type=util control=sequence
//ff:what canonicalSet — 열거값의 순서·중복을 없애고 구분자가 포함된 값도 보존한다
package oapg

import (
	"encoding/json"
	"slices"
)

func canonicalSet(values []string) string {
	if len(values) == 0 {
		return ""
	}
	data, _ := json.Marshal(slices.Compact(slices.Sorted(slices.Values(values))))
	return string(data)
}
