//ff:func feature=oatg type=test control=sequence
//ff:what readNames — 보는 읽기의 이름만 모으고, 루트 통째 읽기가 있으면 참
package oatg

import "testing"

func TestReadNames(t *testing.T) {
	ops := testOps(t)
	e := endpoint{Op: &ops[1], Dir: "services/post"}
	got, whole := readNames(e, []use{{Op: &ops[1], Name: "title"}, {Op: &ops[0], Dir: "x", Name: "tag"}})
	if whole || len(got) != 1 || got[0] != "title" {
		t.Fatalf("%v %v", got, whole)
	}
	if _, whole := readNames(e, []use{{Op: &ops[1], Name: ""}}); !whole {
		t.Fatal("whole root")
	}
}
