//ff:func feature=style type=rule control=iteration dimension=1
//ff:what componentsContrast — 테마 하나에서 컴포넌트마다 대비를 판정한다
package style

// componentsContrast runs contrastFindings on every component in order.
func componentsContrast(th theme, cs []Component) []finding {
	var out []finding
	for _, c := range cs {
		out = append(out, contrastFindings(th, c)...)
	}
	return out
}
