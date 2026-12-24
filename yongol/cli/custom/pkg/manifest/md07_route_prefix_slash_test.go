//ff:func feature=manifest type=test control=sequence
//ff:what md07RoutePrefixSlash — app의 비지 않은 route_prefix가 /로 시작하지 않으면 걸린다
package manifest

import "testing"

func TestMd07RoutePrefixSlash(t *testing.T) {
	expectFindings(t, md07RoutePrefixSlash(testInput(t, "a:\n  route_prefix: /a\nb: {}\n")))
	expectFindings(t, md07RoutePrefixSlash(testInput(t, "a:\n  route_prefix: a\n")), "a.route_prefix")
}
