//ff:func feature=huoa type=test control=sequence
//ff:what matchCall — 경로가 맞으면 Route, 그 경로에 메서드가 있으면 Op, 경로가 없으면 둘 다 nil
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
)

func TestMatchCall(t *testing.T) {
	ops := testOps(t)
	get := func(method, path string) call {
		return matchCall(call{Path: path, Entry: hurl.Entry{Request: hurl.Request{Method: method}}}, ops)
	}
	if c := get("POST", "/posts"); c.Route == nil || c.Op == nil || c.Op.ID != "CreatePost" {
		t.Fatalf("post: %+v", c)
	}
	if c := get("DELETE", "/posts/1"); c.Route == nil || c.Route.ID != "GetPost" || c.Op != nil {
		t.Fatalf("no method: %+v", c)
	}
	if c := get("GET", "/users"); c.Route != nil || c.Op != nil {
		t.Fatalf("no route: %+v", c)
	}
}
