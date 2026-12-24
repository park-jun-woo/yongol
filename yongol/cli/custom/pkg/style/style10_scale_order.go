//ff:func feature=style type=rule control=sequence
//ff:what CSL-002 — 반경·글자 크기·흐림·간격의 크기 이름 순서와 값 순서가 같은가(lint)
package style

// style10ScaleOrder: a larger size name has a larger value in the radius,
// text, blur and spacing scales. It only misleads, so it is lint.
func style10ScaleOrder(set *Set) []finding {
	return withTheme(set, func(th theme) []finding {
		return scaleOrders(th, "radius", "text", "blur", "spacing")
	})
}
