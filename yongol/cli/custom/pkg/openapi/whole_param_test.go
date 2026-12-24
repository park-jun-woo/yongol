//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what wholeParam — 통째 {이름}만 매개변수, 글자와 섞인 마디는 고정 마디
package openapi

import "testing"

func TestWholeParam(t *testing.T) {
	for seg, want := range map[string]bool{"{id}": true, "users": false, "{id}.json": false, "{a}{b}": false, "{": false, "": false} {
		if _, got := wholeParam(seg); got != want {
			t.Errorf("%q: got %v, want %v", seg, got, want)
		}
	}
	if name, _ := wholeParam("{userId}"); name != "userId" {
		t.Errorf("name %q", name)
	}
}
