//ff:func feature=style type=test control=sequence
//ff:what scaleOrders — 주어진 이름공간 순서대로 scaleOrder를 돌려 발견을 잇고, 이름공간이 없으면 발견도 없다
package style

import "testing"

func TestScaleOrders(t *testing.T) {
	s := mustParse(t, "@theme {\n  --radius-sm: 8px;\n  --radius-md: 4px;\n  --blur-sm: 4px;\n  --blur-md: 2px;\n  --text-sm: 1rem;\n  --text-md: 2rem;\n}\n")
	th := theme{Tokens: s.Tokens}
	expectFindings(t, scaleOrders(th, "blur", "radius", "text"), "5:3", "3:3")
	expectFindings(t, scaleOrders(th, "text"))
	expectFindings(t, scaleOrders(th))
}
