//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what usesCookies — cookie·hybrid 전송이 있으면 참, bearer뿐이면 거짓
package manifest

import "testing"

func TestUsesCookies(t *testing.T) {
	bearer := Transport{Mode: ModeBearer}
	for _, tc := range []struct {
		ts   []Transport
		want bool
	}{
		{nil, false},
		{[]Transport{bearer}, false},
		{[]Transport{bearer, {Mode: ModeHybrid}}, true},
		{[]Transport{{Mode: ModeCookie}}, true},
		{[]Transport{{Mode: "unknown"}}, false},
	} {
		if yes, no := usesCookies(tc.ts); yes != tc.want || no == tc.want {
			t.Errorf("transports %v: X-COOKIE=%v X-NO-COOKIE=%v", tc.ts, yes, no)
		}
	}
}
