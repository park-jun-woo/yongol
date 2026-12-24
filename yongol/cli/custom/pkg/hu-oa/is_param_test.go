//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what isParam — 통째 "{이름}"만 참, Hurl 자리표시자·부분 매개변수·빈 괄호는 거짓
package huoa

import "testing"

func TestIsParam(t *testing.T) {
	for s, want := range map[string]bool{"{id}": true, "{{id}}": false, "u-{id}": false, "{}": false, "id": false} {
		if got := isParam(s); got != want {
			t.Errorf("%s: %v", s, got)
		}
	}
}
