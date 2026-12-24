//ff:func feature=style type=test control=sequence
//ff:what CSL-003 — 한 @apply에 같은 유틸리티가 다시 나오면 반복마다 보고하고, 변형이 다르거나 컴포넌트가 다르면 넘어간다
package style

import "testing"

func TestStyle14DuplicateUtility(t *testing.T) {
	set := mustSet(t, "@layer components {\n  .box { @apply px-4 py-2 px-4 px-4 md:px-4; }\n  .card { @apply px-4; }\n}\n")
	got := style14DuplicateUtility(set)
	expectFindings(t, got, "2:27", "2:32")
	if want := "utility px-4 appears twice in .box"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
}
