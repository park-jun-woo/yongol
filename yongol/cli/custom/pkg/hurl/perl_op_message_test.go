//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what perlOpMessage — Rust가 아는 깃발(i m s U u x R)만 쓰면 "", 다른 깃발·빈 깃발·"(?" 아닌 식은 "unrecognized flag"
package hurl

import "testing"

func TestPerlOpMessage(t *testing.T) {
	cases := []struct{ expr, want string }{
		{"(?x", ""},
		{"(?xu:", ""},
		{"(?R-i)", ""},
		{"(?y", "unrecognized flag"},
		{"(?", "unrecognized flag"},
		{"(?<", "unrecognized flag"},
		{"x", "unrecognized flag"},
	}
	for _, c := range cases {
		if got := perlOpMessage(c.expr); got != c.want {
			t.Errorf("perlOpMessage(%q) = %q, want %q", c.expr, got, c.want)
		}
	}
}
