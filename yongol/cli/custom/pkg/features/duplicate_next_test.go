//ff:func feature=features type=test control=sequence
//ff:what duplicateNext — 상태 순서로 다음 상태 목록 안에서 되풀이된 항목을 찾는다(다른 상태의 목록끼리는 겹쳐도 된다)
package features

import "testing"

func TestDuplicateNext(t *testing.T) {
	got := duplicateNext("tables.posts.states", []State{{Name: "a", Next: []string{"b", "b"}}, {Name: "b", Next: []string{"a", "c", "a"}}, {Name: "c", Next: []string{"a"}}})
	expectFindings(t, got, "tables.posts.states.a[1]", "tables.posts.states.b[2]")
	expectFindings(t, duplicateNext("p", nil))
}
