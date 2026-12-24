//ff:func feature=tangdown type=test control=sequence
//ff:what caseKey — 패키지가 다르면 같은 사안 이름도 다른 열쇠
package tangdown

import "testing"

func TestCaseKey(t *testing.T) {
	if caseKey("..", "a") == caseKey("services/x", "a") || caseKey("..", "a") != caseKey("..", "a") {
		t.Error("caseKey must tell packages apart")
	}
}
