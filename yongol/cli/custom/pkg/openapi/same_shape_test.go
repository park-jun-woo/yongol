//ff:func feature=openapi type=test control=sequence
//ff:what sameShape — 매개변수 이름만 다르면 같은 꼴, 고정 마디나 매개변수 자리가 다르면 다른 꼴
package openapi

import "testing"

func TestSameShape(t *testing.T) {
	if !sameShape([]string{"a", "{x}"}, []string{"a", "{y}"}) {
		t.Error("names only differ: want same shape")
	}
	if sameShape([]string{"a", "{x}"}, []string{"b", "{x}"}) || sameShape([]string{"{x}"}, []string{"x"}) {
		t.Error("literal or param place differs: want different shape")
	}
}
