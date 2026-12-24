//ff:func feature=features type=test control=sequence
//ff:what canonTables — only가 nil이면 모든 테이블을 키 순서로, 집합이면 그 안의 것만, 아무것도 없으면 빈 목록(nil 아님)
package features

import "testing"

func TestCanonTables(t *testing.T) {
	doc := &Document{Tables: map[string]Table{"users": {Name: "사용자"}, "posts": {Name: "판매글"}, "tags": {Name: "태그"}}}
	all := canonTables(doc, nil)
	if len(all) != 3 || all[0].Key != "posts" || all[1].Key != "tags" || all[2].Key != "users" {
		t.Errorf("all: %+v", all)
	}
	some := canonTables(doc, map[string]bool{"users": true, "nope": true})
	if len(some) != 1 || some[0].Key != "users" {
		t.Errorf("only: %+v", some)
	}
	if none := canonTables(doc, map[string]bool{}); none == nil || len(none) != 0 {
		t.Errorf("none: %#v", none)
	}
}
