//ff:func feature=manifest type=test control=sequence
//ff:what md04RoutePrefixUnique — app끼리 같은 route_prefix(빈 값 포함)는 두 번째부터 걸린다
package manifest

import "testing"

func TestMd04RoutePrefixUnique(t *testing.T) {
	expectFindings(t, md04RoutePrefixUnique(testInput(t, "a:\n  route_prefix: /a\nb:\n  route_prefix: /b\n")))
	expectFindings(t, md04RoutePrefixUnique(testInput(t, "a:\n  route_prefix: /x\nb:\n  route_prefix: /x\nc:\n  route_prefix: /x\n")), "b.route_prefix", "c.route_prefix")
	expectFindings(t, md04RoutePrefixUnique(testInput(t, "a: {}\nb:\n")), "b.route_prefix")
}
