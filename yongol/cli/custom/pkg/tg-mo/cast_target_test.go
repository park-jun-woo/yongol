//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what castTarget — 형 변환 형 이름(대소문자 무시)별 받기 꼴, 배열이면 array, 모르는 형은 모름
package tgmo

import "testing"

func TestCastTarget(t *testing.T) {
	cases := []struct {
		name  string
		array bool
		want  targetKind
	}{
		{"int2", false, targetInteger},
		{"int4", false, targetInteger},
		{"INT8", false, targetInteger},
		{"bigint", false, targetInteger},
		{"float4", false, targetFloat},
		{"float8", false, targetFloat},
		{"numeric", false, targetDecimal},
		{"decimal", false, targetDecimal},
		{"bool", false, targetBool},
		{"Boolean", false, targetBool},
		{"text", false, targetString},
		{"varchar", false, targetString},
		{"bpchar", false, targetString},
		{"uuid", false, targetString},
		{"date", false, targetString},
		{"timestamptz", false, targetString},
		{"bytea", false, targetBytes},
		{"json", false, targetJSON},
		{"jsonb", false, targetJSON},
		{"int8", true, targetArray},
		{"inet", true, targetArray},
		{"inet", false, targetUnknown},
		{"interval", false, targetUnknown},
		{"time", false, targetUnknown},
		{"", false, targetUnknown},
	}
	for _, c := range cases {
		if got := castTarget(c.name, c.array); got != c.want {
			t.Errorf("castTarget(%q, %v) = %q, want %q", c.name, c.array, got, c.want)
		}
	}
}
