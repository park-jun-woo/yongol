//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.reportUnknownKeys — 명세에 없는 키마다 그 키 위치에 AAV-001
package asyncapi

import (
	"fmt"
	"strings"
)

func (r *reader) reportUnknownKeys(at, keys []string) {
	for _, key := range keys {
		n := find(r.node(at), key).key
		r.report(CodeSpec, n, fmt.Sprintf("AsyncAPI has no key %q at %s", key, "/"+strings.Join(at, "/")), "")
	}
}
