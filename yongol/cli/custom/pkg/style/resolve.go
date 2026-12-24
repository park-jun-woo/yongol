//ff:func feature=style type=util control=iteration dimension=1
//ff:what resolve — 맥락의 유틸리티, 없으면 마지막 변형을 하나씩 떼며 바깥 맥락에서 찾는다
package style

import "strings"

// resolve returns the utility of context ctx, else of the context with the
// last variant dropped, down to the base context "": in dark:hover the
// dark:hover utility wins, then dark, then the base one.
func resolve(m map[string]Utility, ctx string) (Utility, bool) {
	for {
		if u, ok := m[ctx]; ok {
			return u, true
		}
		if ctx == "" {
			return Utility{}, false
		}
		i := strings.LastIndex(ctx, ":")
		ctx = ctx[:max(i, 0)]
	}
}
