//ff:func feature=style type=rule control=sequence
//ff:what CSV-005 — 기준점·컨테이너 토큰이 한 단위로만 쓰였는가
package style

// style08MixedUnits: breakpoints and containers use one unit each.
// Tailwind orders the responsive variants by value and cannot compare rem
// with px, so mixed units put md: and lg: in the wrong cascade order.
func style08MixedUnits(set *Set) []finding {
	return withTheme(set, func(th theme) []finding {
		return append(mixedUnits(scaleTokens(th.Tokens, "breakpoint")), mixedUnits(scaleTokens(th.Tokens, "container"))...)
	})
}
