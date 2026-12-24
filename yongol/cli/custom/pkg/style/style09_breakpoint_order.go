//ff:func feature=style type=rule control=sequence
//ff:what CSV-006 — 기준점·컨테이너의 크기 이름 순서(sm < md < lg …)와 값 순서가 같은가(check)
package style

// style09BreakpointOrder: a larger size name has a larger breakpoint or
// container. md: below sm: would apply in the wrong order and the names
// would lie to the reader of STML.
func style09BreakpointOrder(set *Set) []finding {
	return withTheme(set, func(th theme) []finding {
		return scaleOrders(th, "breakpoint", "container")
	})
}
