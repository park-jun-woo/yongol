//ff:func feature=style type=test control=iteration dimension=1
//ff:what valueFits — 값 꼴(색, 길이, 수, 정수, 행간, 확대, 비율, 아무 값)마다 맞는 값과 안 맞는 값을 가르는가
package style

import "testing"

func TestValueFits(t *testing.T) {
	cases := []struct {
		kind, v string
		want    bool
	}{
		{kindColor, "#fff", true},
		{kindColor, "red", false},
		{kindLength, "0", true},
		{kindLength, "1.5rem", true},
		{kindLength, "-.5px", true},
		{kindLength, "4", false},
		{kindNumber, "700", true},
		{kindNumber, "bold", false},
		{kindInteger, "4", true},
		{kindInteger, "-4", false},
		{kindLeading, "1.5", true},
		{kindLeading, "24px", true},
		{kindLeading, "normal", false},
		{kindZoom, "1.25", true},
		{kindZoom, "150%", true},
		{kindZoom, "big", false},
		{kindRatio, "16 / 9", true},
		{kindRatio, "1.5", true},
		{kindRatio, "16:9", false},
		{kindAny, "ease-in", true},
		{kindAny, "", false},
	}
	for _, tc := range cases {
		if got := valueFits(tc.kind, tc.v); got != tc.want {
			t.Errorf("valueFits(%q, %q) = %v, want %v", tc.kind, tc.v, got, tc.want)
		}
	}
}
