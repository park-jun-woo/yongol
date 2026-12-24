//ff:func feature=huoa type=test control=sequence
//ff:what bestRoute — 글자 segment가 가장 많은 경로(정적 경로가 매개변수 경로를 이긴다), 맞는 것이 없으면 nil
package huoa

import "testing"

func TestBestRoute(t *testing.T) {
	ops := testOps(t)
	if o := bestRoute(ops, splitPath("/posts/latest")); o == nil || o.ID != "LatestPost" {
		t.Fatalf("static: %+v", o)
	}
	if o := bestRoute(ops, splitPath("/posts/{{id}}")); o == nil || o.ID != "GetPost" {
		t.Fatalf("param: %+v", o)
	}
	if o := bestRoute(ops, splitPath("/posts")); o == nil || o.ID != "ListPosts" {
		t.Fatalf("first of route: %+v", o)
	}
	if o := bestRoute(ops, splitPath("/users")); o != nil {
		t.Fatalf("none: %+v", o)
	}
}
