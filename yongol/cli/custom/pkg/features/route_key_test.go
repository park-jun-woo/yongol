//ff:func feature=features type=test control=sequence
//ff:what routeKey — 경로 변수 이름을 지워 같은 라우트는 같은 열쇠, 메서드나 끝의 /가 다르면 다른 열쇠
package features

import "testing"

func TestRouteKey(t *testing.T) {
	if got := routeKey("GET", "/posts/{id}/images/{imageId}"); got != "GET /posts/{}/images/{}" {
		t.Errorf("got %q", got)
	}
	if routeKey("GET", "/posts/{id}") != routeKey("GET", "/posts/{postId}") {
		t.Error("path variable names must not matter")
	}
	if routeKey("GET", "/posts") == routeKey("GET", "/posts/") {
		t.Error("a trailing / must matter")
	}
	if routeKey("GET", "/posts") == routeKey("POST", "/posts") {
		t.Error("the method must matter")
	}
}
