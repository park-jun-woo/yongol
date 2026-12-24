//ff:func feature=style type=test control=iteration dimension=1
//ff:what channels — 불투명 색 함수의 세 채널을 채널마다 다른 전체값의 퍼센트로 읽고 반투명·잘못된 인자는 거부한다
package style

import "testing"

func TestChannels(t *testing.T) {
	full := [3]float64{255, 1, 360}
	cases := []struct {
		in   string
		want [3]float64
		ok   bool
	}{
		{"rgb(100% 50% 25%)", [3]float64{255, 0.5, 90}, true},
		{"rgb(10, 0.2, 30deg)", [3]float64{10, 0.2, 30}, true},
		{"rgb(1 2 3 / 100%)", [3]float64{1, 2, 3}, true},
		{"rgb(1 2 3 / 0.5)", [3]float64{}, false},
		{"rgb(1 x 3)", [3]float64{}, false},
		{"rgb(1 2)", [3]float64{}, false},
	}
	for _, tc := range cases {
		if got, ok := channels(tc.in, full); got != tc.want || ok != tc.ok {
			t.Errorf("channels(%q) = %v, %v; want %v, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
