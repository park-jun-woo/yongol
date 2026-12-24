//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what jsonPathSteps — 이름·번호 단계를 읽고 와일드카드·필터·재귀 앞에서 멈추며, "$"로 시작하지 않으면 거짓
package huoa

import "testing"

func TestJSONPathSteps(t *testing.T) {
	for p, want := range map[string]string{
		"$":               "[]",
		"$.a.b":           "[{a false} {b false}]",
		"$.items[0]['x']": "[{items false} { true} {x false}]",
		`$["a"].b`:        "[{a false} {b false}]",
		"$.a..b":          "[{a false}]",
		"$.a.*":           "[{a false}]",
		"$.a[*].b":        "[{a false}]",
		"$.a[?(@.x)]":     "[{a false}]",
		"$.a[0:2]":        "[{a false}]",
		"$.a[-1]":         "[{a false}]",
		"$x":              "[]",
	} {
		steps, ok := jsonPathSteps(p)
		if got := sprint(steps); !ok || got != want {
			t.Errorf("%s: %s %v", p, got, ok)
		}
	}
	if _, ok := jsonPathSteps("a.b"); ok {
		t.Error("not rooted")
	}
}
