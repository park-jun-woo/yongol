//ff:func feature=csst type=test control=iteration dimension=1
//ff:what wordIn — 앞뒤가 [A-Za-z0-9_-]가 아닌 곳의 이름만 낱말로 본다(글 처음·끝, 따옴표·공백·백틱 경계, 둘째 나옴)
package csst

import "testing"

func TestWordIn(t *testing.T) {
	cases := []struct {
		text, name string
		want       bool
	}{
		{"btn", "btn", true},
		{`className="btn big"`, "btn", true},
		{"`card ${x}`", "card", true},
		{"btn-primary", "btn", false},
		{"my-btn", "btn", false},
		{"btn_x Btn2 abtn", "btn", false},
		{"btn-x btn", "btn", true},
		{"", "btn", false},
		{"btn", "", false},
	}
	for _, c := range cases {
		if got := wordIn(c.text, c.name); got != c.want {
			t.Errorf("wordIn(%q, %q) = %v, want %v", c.text, c.name, got, c.want)
		}
	}
}
