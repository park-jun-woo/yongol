//ff:func feature=features type=test control=sequence
//ff:what keyPresent — 누락, nil·false, 키 추가와 해석되지 않은 CtxRef를 가진 맵의 키 존재 판정
package features

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestKeyPresent(t *testing.T) {
	index := map[string]any{
		"ref":   tangine.CtxRef{Path: []string{"absent"}},
		"nil":   nil,
		"false": false,
	}
	present := keyPresent(index)
	if !present("ref") || !present("nil") || !present("false") || present("later") {
		t.Fatal("only the keys should determine presence")
	}
	index["later"] = 0
	if !present("later") {
		t.Fatal("inserted key is missing")
	}
	if keyPresent(map[string]Table(nil))("users") {
		t.Fatal("nil table map must be empty")
	}
}
