//ff:func feature=manifest type=test control=sequence
//ff:what mx03TrustedProxies — IP·CIDR은 통과, 그 밖의 값은 trusted_proxies[i]에서 걸린다
package manifest

import "testing"

func TestMx03TrustedProxies(t *testing.T) {
	expectFindings(t, mx03TrustedProxies(testInput(t, "kind: Project\n")))
	ok := "backend:\n  http:\n    trusted_proxies: [10.0.0.0/8, 127.0.0.1, \"::1\"]\n"
	expectFindings(t, mx03TrustedProxies(testInput(t, ok)))
	bad := "backend:\n  http:\n    trusted_proxies: [10.0.0.1, proxy.local, 10.0.0.0/33]\n"
	expectFindings(t, mx03TrustedProxies(testInput(t, bad)), "backend.http.trusted_proxies[1]", "backend.http.trusted_proxies[2]")
}
