//ff:func feature=openapi type=test control=sequence
//ff:what observeConflict — 메서드가 다르면 통과, 같은 메서드·경로는 앞 항목 번호로, paths와 부딪치면 그 경로로
package openapi

import "testing"

func TestObserveConflict(t *testing.T) {
	seen := map[string]int{}
	item := func(method, path string) map[string]any { return map[string]any{"method": method, "path": path} }
	if got := observeConflict(item("GET", "/a"), 0, seen, nil) + observeConflict(item("PUT", "/a"), 1, seen, nil); got != "" {
		t.Errorf("distinct routes: %q", got)
	}
	if got := observeConflict(item("PUT", "/a"), 2, seen, nil); got != "repeats PUT /a of item 1" {
		t.Errorf("repeat: %q", got)
	}
	if got := observeConflict(item("GET", "/b"), 3, seen, []string{"/a", "/{id}"}); got != "path /b falls on the path /{id} the document already declares" {
		t.Errorf("declared path: %q", got)
	}
}
