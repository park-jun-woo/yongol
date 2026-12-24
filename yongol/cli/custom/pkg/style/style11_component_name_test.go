//ff:func feature=style type=test control=sequence
//ff:what CSV-007 — 소문자 kebab-case가 아닌 컴포넌트 클래스 이름을 앱 시트에서 보고한다
package style

import "testing"

func TestStyle11ComponentName(t *testing.T) {
	set := mustSet(t, "@layer components {\n  .btn-primary { @apply px-4; }\n  .btnPrimary { @apply px-4; }\n  .btn_x { @apply px-4; }\n  .card2 { @apply px-4; }\n}\n")
	set.Shared.Components = append(set.Shared.Components, Component{Name: "x-2"}, Component{Name: "a9-b2"})
	got := style11ComponentName(set)
	expectFindings(t, got, "3:3", "4:3")
	if want := "component class .btnPrimary is not lowercase kebab-case"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
	set.Shared.Components = []Component{{Name: "2-x"}, {Name: "a--b"}, {Name: "a-"}, {Name: ""}}
	if invalid := style11ComponentName(set); len(invalid) != 4 {
		t.Errorf("invalid names: %v", invalid)
	}
}
