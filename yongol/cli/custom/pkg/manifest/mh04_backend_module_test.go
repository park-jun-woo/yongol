//ff:func feature=manifest type=test control=sequence
//ff:what mh04BackendModule — 모듈이 있으면 통과, 비었거나 공백뿐이면 걸린다
package manifest

import "testing"

func TestMh04BackendModule(t *testing.T) {
	expectFindings(t, mh04BackendModule(testInput(t, "backend:\n  module: local/generated\n")))
	expectFindings(t, mh04BackendModule(testInput(t, "backend:\n  module: bad name\n")), "backend.module")
	expectFindings(t, mh04BackendModule(testInput(t, "backend:\n  module: example.com/shop\n")))
	expectFindings(t, mh04BackendModule(testInput(t, "backend:\n  module: \" \"\n")), "backend.module")
	expectFindings(t, mh04BackendModule(testInput(t, "kind: Project\n")), "backend.module")
}
