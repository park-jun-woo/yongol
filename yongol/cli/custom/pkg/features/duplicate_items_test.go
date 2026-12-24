//ff:func feature=features type=test control=sequence
//ff:what duplicateItems — 앞에 나온 항목이 다시 나올 때마다 찾고, 빈 항목의 되풀이는 넘어간다
package features

import (
	"strings"
	"testing"
)

func TestDuplicateItems(t *testing.T) {
	got := duplicateItems("tables.posts.states", []string{"a", "b", "a", "", "", "a"})
	expectFindings(t, got, "tables.posts.states[2]", "tables.posts.states[5]")
	if !strings.Contains(got[0].Message, `tables.posts.states lists "a" twice`) {
		t.Errorf("message: %s", got[0].Message)
	}
	expectFindings(t, duplicateItems("x", nil))
}
