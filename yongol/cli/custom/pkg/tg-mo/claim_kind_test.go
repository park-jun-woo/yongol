//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what claimKind — 정수 형은 integer, string·uuid는 string, bool, []string은 array, 그 밖은 모름
package tgmo

import "testing"

func TestClaimKind(t *testing.T) {
	for typ, want := range map[string]valueKind{
		"int64": valueInteger, "int32": valueInteger, "int": valueInteger,
		"string": valueString, "uuid": valueString,
		"bool":     valueBool,
		"[]string": valueArray,
		"float64":  valueUnknown, "[]int64": valueUnknown, "": valueUnknown, "Int64": valueUnknown,
	} {
		if got := claimKind(typ); got != want {
			t.Errorf("claimKind(%q) = %q, want %q", typ, got, want)
		}
	}
}
