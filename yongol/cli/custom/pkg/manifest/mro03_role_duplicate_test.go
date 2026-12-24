//ff:func feature=manifest type=test control=sequence
//ff:what mro03RoleDuplicate — 같은 id의 뒤 항목이 걸리고, 빈 id는 MFV-072 몫이라 넘긴다
package manifest

import "testing"

func TestMro03RoleDuplicate(t *testing.T) {
	expectFindings(t, mro03RoleDuplicate(testInput(t, "roles:\n  - {id: editor, desc: a}\n  - {id: viewer, desc: b}\n")))
	expectFindings(t, mro03RoleDuplicate(testInput(t, "roles:\n  - {id: editor, desc: a}\n  - {desc: b}\n  - {desc: c}\n  - {id: editor, desc: d}\n")), "roles[3].id")
}
