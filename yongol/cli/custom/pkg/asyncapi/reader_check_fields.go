//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkFields — 객체의 키가 부분집합 안인지(밖이면 AAV-004), x-yongol* 키가 아는 것이고 제자리인지(AAV-005)
package asyncapi

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// extensionPrefix starts every extension key that belongs to yongol.
const extensionPrefix = "x-yongol"

// errorKey is the only yongol extension: it names, on a channel, the
// message that carries a refusal.
const errorKey = extensionPrefix + "-error"

// checkFields reports the keys of n, an object of the given kind, that
// yongol does not read. Other x-* keys are the author's own.
func (r *reader) checkFields(n *yaml.Node, kind string) {
	for _, e := range entries(n) {
		key := e.key.Value
		if strings.HasPrefix(key, extensionPrefix) {
			r.checkExtension(e.key, kind)
			continue
		}
		if strings.HasPrefix(key, "x-") || allowed(kind, key) {
			continue
		}
		r.report(CodeUnsupported, e.key, fmt.Sprintf("yongol does not support the key %q in the %s object", key, kind), fieldAdvice[kind+"."+key])
	}
}
