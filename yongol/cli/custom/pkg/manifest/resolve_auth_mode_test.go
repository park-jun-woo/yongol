//ff:func feature=manifest type=test control=sequence
//ff:what resolveAuthMode — 선언값 우선, 비면 jwt는 bearer 그 밖은 cookie
package manifest

import "testing"

func TestResolveAuthMode(t *testing.T) {
	if got := resolveAuthMode(&Auth{Type: "jwt"}); got != ModeBearer {
		t.Errorf("empty mode + jwt = %q, want bearer", got)
	}
	if got := resolveAuthMode(&Auth{Type: "session"}); got != ModeCookie {
		t.Errorf("empty mode + other type = %q, want cookie", got)
	}
	if got := resolveAuthMode(&Auth{}); got != ModeCookie {
		t.Errorf("empty mode + empty type = %q, want cookie", got)
	}
	if got := resolveAuthMode(&Auth{Type: "jwt", Mode: ModeHybrid}); got != ModeHybrid {
		t.Errorf("declared mode must win: %q", got)
	}
	if got := resolveAuthMode(&Auth{Mode: "weird"}); got != "weird" {
		t.Errorf("unknown declared value is returned as is: %q", got)
	}
}
