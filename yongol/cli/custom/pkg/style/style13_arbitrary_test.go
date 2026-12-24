//ff:func feature=style type=test control=sequence
//ff:what CSV-012 — @apply의 임의 값·임의 속성·변수 축약·임의 변형을 유틸리티 위치에 보고한다
package style

import "testing"

func TestStyle13Arbitrary(t *testing.T) {
	set := mustSet(t, "@layer components {\n  .box { @apply p-[13px] bg-primary [mask-type:luminance] w-(--x) data-[x]:p-4 px-4; }\n}\n")
	got := style13Arbitrary(set)
	expectFindings(t, got, "2:17", "2:37", "2:59", "2:67")
	if want := "utility p-[13px] of .box uses an arbitrary value"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
	if want := "utility data-[x]:p-4 of .box uses an arbitrary value"; got[3].Message != want {
		t.Errorf("message = %q, want %q", got[3].Message, want)
	}
	if got := style13Arbitrary(mustSet(t, "@layer components {\n  .ok { @apply px-4 md:py-2; }\n}\n")); len(got) != 0 {
		t.Errorf("theme utilities: %+v", got)
	}
}
