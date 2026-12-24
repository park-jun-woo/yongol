//ff:func feature=generate type=test control=sequence
//ff:what flowImport 시험 — app TANGDOWN 패키지 디렉터리의 생성 패키지 경로(루트는 internal/tangdown/<app>/services)
package generate

import "testing"

func TestFlowImport(t *testing.T) {
	if got := flowImport("example.com/be", "admin", "account"); got != "example.com/be/internal/tangdown/admin/services/account" {
		t.Errorf("got %q", got)
	}
	if got := flowImport("m", "shop", "."); got != "m/internal/tangdown/shop/services" {
		t.Errorf("got %q", got)
	}
}
