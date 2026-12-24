//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what isErrorStatus — 400~599, 4XX·5XX(소문자 포함), default는 오류 상태이고 그 밖은 아니다
package openapi

import "testing"

func TestIsErrorStatus(t *testing.T) {
	for key, want := range map[string]bool{
		"400": true, "404": true, "599": true, "4XX": true, "5XX": true, "4xx": true, "default": true,
		"200": false, "204": false, "399": false, "600": false, "2XX": false, "3XX": false, "abc": false,
	} {
		if got := isErrorStatus(key); got != want {
			t.Errorf("%s: got %v, want %v", key, got, want)
		}
	}
}
