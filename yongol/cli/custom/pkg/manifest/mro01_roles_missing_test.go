//ff:func feature=manifest type=test control=sequence
//ff:what mro01RolesMissing — roles 키가 없거나 값 없이 적히면 걸리고, roles: []와 선언한 목록은 통과
package manifest

import "testing"

func TestMro01RolesMissing(t *testing.T) {
	expectFindings(t, mro01RolesMissing(testInput(t, "kind: Project\n")), "roles")
	expectFindings(t, mro01RolesMissing(testInput(t, "roles:\n")), "roles")
	expectFindings(t, mro01RolesMissing(testInput(t, "roles: []\n")))
	expectFindings(t, mro01RolesMissing(testInput(t, "roles:\n  - {id: editor, desc: 글을 고치는 사용자}\n")))
}
