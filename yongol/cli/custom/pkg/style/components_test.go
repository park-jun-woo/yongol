//ff:func feature=style type=test control=iteration dimension=1
//ff:what components — 앱 시트의 모든 컴포넌트 클래스를 선언 순서로 모으고, 시트가 없으면 없다
package style

import (
	"fmt"
	"testing"
)

func TestComponents(t *testing.T) {
	set := mustSet(t, "@layer components {\n  .a { @apply px-4; }\n  .b { @apply px-4; }\n}\n@layer components {\n  .c { @apply px-4; }\n}\n")
	var names []string
	for _, c := range components(set) {
		names = append(names, c.Name)
	}
	if got := fmt.Sprint(names); got != "[a b c]" {
		t.Errorf("components = %s, want [a b c]", got)
	}
	if got := components(&Set{}); len(got) != 0 {
		t.Errorf("empty set: %+v", got)
	}
}
