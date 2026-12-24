//ff:func feature=style type=test control=sequence
//ff:what CSV-008 — 한 시트에서 같은 컴포넌트 클래스를 두 번 선언하면 첫 줄을 알려 준다
package style

import "testing"

func TestStyle12DuplicateComponent(t *testing.T) {
	set := mustSet(t, "@layer components {\n  .btn { @apply px-4; }\n  .card { @apply p-4; }\n  .btn { @apply py-2; }\n  .btn { @apply py-4; }\n}\n")
	got := style12DuplicateComponent(set)
	expectFindings(t, got, "4:3", "5:3")
	if want := "component class .btn is already declared on line 2"; got[1].Message != want {
		t.Errorf("message = %q, want %q", got[1].Message, want)
	}
}
