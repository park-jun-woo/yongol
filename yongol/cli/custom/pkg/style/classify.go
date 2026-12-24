//ff:func feature=style type=util control=iteration dimension=1
//ff:what classify — 토큰 이름을 Tailwind v4 네임스페이스·키·하위 속성·초기화 여부로 나눈다(가장 긴 네임스페이스)
package style

import "strings"

// classify splits a token name by the longest namespace it starts with.
// "--*" is the global reset (namespace "*"). A name that matches no
// namespace has an empty namespace and the whole name after "--" as key.
func classify(name string) (ns, key, sub string, reset bool) {
	body := strings.TrimPrefix(name, "--")
	if body == "*" {
		return "*", "*", "", true
	}
	if i := strings.Index(body, "--"); i >= 0 {
		body, sub = body[:i], body[i+2:]
	}
	key = body
	for _, n := range namespaces {
		if len(n) > len(ns) && (body == n || strings.HasPrefix(body, n+"-")) {
			ns, key = n, strings.TrimPrefix(strings.TrimPrefix(body, n), "-")
		}
	}
	return ns, key, sub, key == "*"
}
