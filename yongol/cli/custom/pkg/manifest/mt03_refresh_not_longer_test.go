//ff:func feature=manifest type=test control=sequence
//ff:what mt03RefreshNotLonger — refresh가 access 이하면 걸리고 파싱 불가·auth 없음은 통과
package manifest

import "testing"

func TestMt03RefreshNotLonger(t *testing.T) {
	expectFindings(t, mt03RefreshNotLonger(testInput(t, "backend:\n  auth:\n    type: jwt\n")))
	expectFindings(t, mt03RefreshNotLonger(testInput(t, "backend:\n  auth:\n    access_token_ttl: 1h\n    refresh_token_ttl: 1h\n")), "backend.auth.refresh_token_ttl")
	expectFindings(t, mt03RefreshNotLonger(testInput(t, "backend:\n  auth:\n    access_token_ttl: 1h\n    refresh_token_ttl: 30m\n")), "backend.auth.refresh_token_ttl")
	expectFindings(t, mt03RefreshNotLonger(testInput(t, "backend:\n  auth:\n    access_token_ttl: 7d\n")))
	expectFindings(t, mt03RefreshNotLonger(testInput(t, "backend:\n  auth:\n    refresh_token_ttl: 7d\n")))
	expectFindings(t, mt03RefreshNotLonger(testInput(t, "kind: Project\n")))
}
