//ff:func feature=tgmo type=test control=sequence
//ff:what aggregateExpr — 집계 호출과 COALESCE로 감싼 집계만
package tgmo

import "testing"

func TestAggregateExpr(t *testing.T) {
	for _, e := range []string{"count(*)", "COUNT(*)::BIGINT", "COALESCE(SUM(amount), 0)", " max(x)"} {
		if !aggregateExpr(e) {
			t.Errorf("%s", e)
		}
	}
	for _, e := range []string{"id", "coalesce(x, 0)", "counter"} {
		if aggregateExpr(e) {
			t.Errorf("%s", e)
		}
	}
}
