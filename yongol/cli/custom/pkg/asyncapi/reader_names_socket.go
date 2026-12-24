//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what reader.namesSocket — servers 가운데 protocol이 ws·wss(대소문자 무시)인 것이 있는지
package asyncapi

import (
	"slices"
	"strings"
)

func (r *reader) namesSocket() bool {
	return slices.ContainsFunc(entries(find(r.root, "servers").val), func(e entry) bool {
		p := strings.ToLower(strings.TrimSpace(text(find(r.follow(e.val), "protocol").val)))
		return p == "ws" || p == "wss"
	})
}
