//ff:func feature=tgmo type=test control=sequence
//ff:what transitionKey — 테이블과 사안 이름을 섞이지 않게 이음
package tgmo

import "testing"

func TestTransitionKey(t *testing.T) {
	if transitionKey("a", "b c") == transitionKey("a b", "c") || transitionKey("posts", "x") != "posts\x00x" {
		t.Fatal("transitionKey")
	}
}
