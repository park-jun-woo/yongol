//ff:func feature=asyncapi type=rule control=iteration dimension=2
//ff:what reader.checkComponentNames — components 아래 이름은 명세의 ^[a-zA-Z0-9\.\-_]+$여야 한다(공식 스키마는 어긋난 이름을 검사 없이 넘긴다)
package asyncapi

import (
	"fmt"
	"regexp"
	"strings"
)

var componentName = regexp.MustCompile(`^[a-zA-Z0-9.\-_]+$`)

// checkComponentNames enforces the name pattern of the Components Object.
// The official schema uses patternProperties without closing the object, so
// an entry with another name would pass it unread.
func (r *reader) checkComponentNames() {
	for _, group := range entries(find(r.root, "components").val) {
		if strings.HasPrefix(group.key.Value, "x-") {
			continue
		}
		for _, e := range entries(group.val) {
			if !componentName.MatchString(e.key.Value) {
				r.report(CodeSpec, e.key, fmt.Sprintf("component name %q must match %s", e.key.Value, componentName), "")
			}
		}
	}
}
