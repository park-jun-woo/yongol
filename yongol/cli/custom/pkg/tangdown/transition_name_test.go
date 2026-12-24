//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what transitionName — "A → B" 꼴만 from, to로 가르고 나머지는 false인지 본다
package tangdown

import "testing"

func TestTransitionName(t *testing.T) {
	from, to, ok := transitionName("draft → published")
	if !ok || from != "draft" || to != "published" {
		t.Fatalf("got %q %q %v", from, to, ok)
	}
	for _, name := range []string{"draft", " → published", "draft → ", "a b → c", "a → b → c", "a->b"} {
		if f, g, ok := transitionName(name); ok || f != "" || g != "" {
			t.Errorf("transitionName(%q) = %q %q %v, want not a transition", name, f, g, ok)
		}
	}
}
