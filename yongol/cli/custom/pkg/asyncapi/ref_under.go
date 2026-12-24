//ff:func feature=asyncapi type=util control=sequence
//ff:what refUnder — Reference Object의 $ref가 주어진 자리 바로 아래 이름 하나를 가리키면 그 이름
package asyncapi

import (
	"slices"

	"gopkg.in/yaml.v3"
)

func refUnder(n *yaml.Node, place ...string) (string, bool) {
	tokens, ok := pointer(text(find(n, "$ref").val))
	last := len(tokens) - 1
	if !ok || last != len(place) || !slices.Equal(tokens[:last], place) {
		return "", false
	}
	return tokens[last], true
}
