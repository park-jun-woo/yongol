//ff:func feature=style type=rule control=iteration dimension=1
//ff:what scaleOrders — 테마 하나에서 여러 네임스페이스의 크기 순서를 차례로 판정한다
package style

// scaleOrders runs scaleOrder on every namespace of nss in order.
func scaleOrders(th theme, nss ...string) []finding {
	var out []finding
	for _, ns := range nss {
		out = append(out, scaleOrder(scaleTokens(th.Tokens, ns))...)
	}
	return out
}
