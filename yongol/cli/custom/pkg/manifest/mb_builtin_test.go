//ff:func feature=manifest type=test control=sequence
//ff:what mbBuiltin — 블록 없음·빈 값·postgres·memory는 통과, 다른 값은 <name>.backend에서 걸린다
package manifest

import (
	"testing"
)

func TestMbBuiltin(t *testing.T) {
	expectFindings(t, mbBuiltin("queue", nil))
	expectFindings(t, mbBuiltin("queue", &BuiltinBackend{}))
	expectFindings(t, mbBuiltin("queue", &BuiltinBackend{Backend: "postgres"}))
	expectFindings(t, mbBuiltin("cache", &BuiltinBackend{Backend: "memory"}))
	expectFindings(t, mbBuiltin("queue", &BuiltinBackend{Backend: "kafka"}), "queue.backend")
}
