//ff:func feature=manifest type=test control=sequence
//ff:what mr05Key — key가 ip가 아니면 걸린다(R-8 key: user), 생략과 ip는 통과
package manifest

import "testing"

func TestMr05Key(t *testing.T) {
	expectFindings(t, mr05Key(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m}\n    Signup: {rate: 5, period: 1m, key: ip}\n")))
	// R-8
	expectFindings(t, mr05Key(testInput(t, "backend:\n  rate_limit:\n    Login: {rate: 5, period: 1m, key: user}\n")), "backend.rate_limit.Login.key")
}
