//ff:func feature=stoa type=test control=sequence
//ff:what paramNames — 경로 항목과 operation의 파라미터 이름 집합
package stoa

import (
	"maps"
	"slices"
	"testing"
)

func TestParamNames(t *testing.T) {
	in := fixtureInput(t, "<main data-route=\"/\"></main>\n")
	got := slices.Sorted(maps.Keys(paramNames(in.Ops[opKey{App: "blog", ID: "GetPost"}])))
	if !slices.Equal(got, []string{"X-Trace", "id"}) {
		t.Fatalf("%v", got)
	}
}
