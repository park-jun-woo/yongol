//ff:func feature=asyncapi type=parser control=selection
//ff:what scalar — YAML 스칼라의 JSON 값(수는 json.Number). 따옴표 없는 날짜는 문자열, JSON에 없는 값은 오류
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// scalar returns the JSON value of a scalar node. An unquoted date is a
// string, as in YAML 1.2.
func scalar(n *yaml.Node) (any, error) {
	switch n.Tag {
	case "!!str":
		return n.Value, nil
	case "!!null":
		return nil, nil
	case "!!bool":
		var b bool
		err := n.Decode(&b)
		return b, err
	case "!!int", "!!float":
		return number(n)
	case "!!timestamp":
		if n.Style&yaml.TaggedStyle == 0 {
			return n.Value, nil
		}
	}
	return nil, fmt.Errorf("tag %s has no JSON value", n.Tag)
}
