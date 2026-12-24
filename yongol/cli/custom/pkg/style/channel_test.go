//ff:func feature=style type=test control=iteration dimension=1
//ff:what channel — 색 함수 인자 하나를 수(deg 꼬리 무시) 또는 전체값의 퍼센트로 읽고 수가 아니면 거부한다
package style

import "testing"

func TestChannel(t *testing.T) {
	cases := []struct {
		in   string
		full float64
		want float64
		ok   bool
	}{
		{"50%", 255, 127.5, true},
		{"100%", 0.4, 0.4, true},
		{"120deg", 360, 120, true},
		{"0.5", 1, 0.5, true},
		{"-10", 360, -10, true},
		{"none", 1, 0, false},
		{"%", 1, 0, false},
	}
	for _, tc := range cases {
		if got, ok := channel(tc.in, tc.full); got != tc.want || ok != tc.ok {
			t.Errorf("channel(%q, %v) = %v, %v; want %v, %v", tc.in, tc.full, got, ok, tc.want, tc.ok)
		}
	}
}
