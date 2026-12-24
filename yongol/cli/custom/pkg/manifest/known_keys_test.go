//ff:func feature=manifest type=test control=sequence
//ff:what knownKeys — 필드 표의 키를 정렬해 돌려주고, 빈 표는 빈 목록
package manifest

import (
	"strings"
	"testing"
)

func TestKnownKeys(t *testing.T) {
	if got := strings.Join(knownKeys(map[string]int{"rate": 0, "key": 2, "period": 1}), ","); got != "key,period,rate" {
		t.Errorf("got %q", got)
	}
	if got := knownKeys(map[string]int{}); len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
}
