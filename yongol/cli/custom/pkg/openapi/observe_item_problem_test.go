//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what observeItemProblem — 네 키가 정해진 값이면 "", 오타 키·빠진 키·null·다른 형·모르는 값·GET 아닌 wss는 까닭
package openapi

import (
	"maps"
	"strings"
	"testing"
)

func TestObserveItemProblem(t *testing.T) {
	for _, c := range []struct {
		set  map[string]any // laid over a valid item
		drop string
		want string // a part of the reason, "" for a valid item
	}{
		{nil, "", ""},
		{map[string]any{"method": "OPTIONS", "auth": "bearer"}, "", ""},
		{map[string]any{"kind": "wss"}, "", ""},
		{map[string]any{"kind": "wss", "method": "POST"}, "", "GET only"},
		{map[string]any{"methods": "GET"}, "", `unknown key "methods"`},
		{map[string]any{"Path": "/"}, "path", `unknown key "Path"`},
		{nil, "method", "method must be"},
		{nil, "path", "path must be a string"},
		{nil, "kind", "kind must be"},
		{nil, "auth", "auth must be"},
		{map[string]any{"auth": nil}, "", "auth must be"},
		{map[string]any{"path": nil}, "", "path must be a string"},
		{map[string]any{"path": ""}, "", "start with /"},
		{map[string]any{"method": "TRACE"}, "", "method must be"},
		{map[string]any{"kind": "ws"}, "", "kind must be"},
		{map[string]any{"auth": []any{"public"}}, "", "auth must be"},
	} {
		item := map[string]any{"method": "GET", "path": "/", "kind": "http", "auth": "session"}
		maps.Copy(item, c.set)
		delete(item, c.drop)
		if got := observeItemProblem(item); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%v: got %q, want %q", item, got, c.want)
		}
	}
	if observeItemProblem("GET /") == "" || observeItemProblem(nil) == "" {
		t.Error("an item that is no mapping passes")
	}
}
