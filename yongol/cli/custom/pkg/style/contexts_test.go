//ff:func feature=style type=test control=sequence
//ff:what contexts — 두 맵의 변형 맥락 합집합을 정렬해 돌려준다
package style

import (
	"fmt"
	"testing"
)

func TestContexts(t *testing.T) {
	a := map[string]Utility{"": {}, "hover": {}}
	b := map[string]Utility{"dark": {}, "hover": {}, "dark:hover": {}}
	if got := fmt.Sprintf("%q", contexts(a, b)); got != `["" "dark" "dark:hover" "hover"]` {
		t.Errorf("contexts = %s", got)
	}
	if got := contexts(nil, nil); len(got) != 0 {
		t.Errorf("contexts(nil, nil) = %q", got)
	}
}
