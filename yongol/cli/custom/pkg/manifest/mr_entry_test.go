//ff:func feature=manifest type=test control=sequence
//ff:what mrEntry — nil 항목은 영 값, 값이 있으면 그 값
package manifest

import (
	"testing"
)

func TestMrEntry(t *testing.T) {
	if r := mrEntry(nil); r != (RateLimit{}) {
		t.Errorf("nil: got %+v", r)
	}
	want := RateLimit{Rate: 5, Period: "1m", Key: "ip"}
	if r := mrEntry(&want); r != want {
		t.Errorf("declared: got %+v", r)
	}
}
