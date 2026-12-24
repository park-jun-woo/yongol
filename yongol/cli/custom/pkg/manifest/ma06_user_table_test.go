//ff:func feature=manifest type=test control=sequence
//ff:what ma06UserTable — user_table이 있거나 auth가 없으면 통과, 비면 걸린다
package manifest

import "testing"

func TestMa06UserTable(t *testing.T) {
	expectFindings(t, ma06UserTable(testInput(t, "backend:\n  auth:\n    user_table: users\n")))
	expectFindings(t, ma06UserTable(testInput(t, "kind: Project\n")))
	expectFindings(t, ma06UserTable(testInput(t, "backend:\n  auth:\n    type: jwt\n")), "backend.auth.user_table")
}
