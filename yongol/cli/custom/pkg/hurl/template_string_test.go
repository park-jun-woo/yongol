//ff:func feature=hurl type=test control=sequence
//ff:what Template.String — 빈 틀은 "", 리터럴은 풀린 글자 그대로, 자리표시자는 {{이름}}(함수 포함)
package hurl

import "testing"

func TestTemplateString(t *testing.T) {
	if got := (Template{}).String(); got != "" {
		t.Errorf("empty template: %q", got)
	}
	tpl := Template{Parts: []TemplatePart{
		{Placeholder: &Placeholder{Name: "host"}},
		{Text: "/users/\"a\"?q="},
		{Placeholder: &Placeholder{Name: "newUuid", Function: true}},
	}}
	if got, want := tpl.String(), `{{host}}/users/"a"?q={{newUuid}}`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
