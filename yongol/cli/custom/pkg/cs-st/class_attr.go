//ff:func feature=csst type=util control=iteration dimension=1
//ff:what classAttr — 요소에 적힌 class 속성(없으면 false)
package csst

import "github.com/park-jun-woo/stml"

// classAttr finds the class attribute of el as written.
func classAttr(el *stml.Element) (stml.Attr, bool) {
	for _, a := range el.Attrs {
		if a.Name == "class" {
			return a, true
		}
	}
	return stml.Attr{}, false
}
