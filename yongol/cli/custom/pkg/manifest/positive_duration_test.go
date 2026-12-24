//ff:func feature=manifest type=test control=sequence
//ff:what positiveDuration — 양수 Go duration만 참(7d, 0s, -1m, 빈 값은 거짓)
package manifest

import "testing"

func TestPositiveDuration(t *testing.T) {
	if !positiveDuration("15m") || !positiveDuration("168h") {
		t.Error("15m and 168h are positive durations")
	}
	if positiveDuration("7d") || positiveDuration("0s") || positiveDuration("-1m") || positiveDuration("") {
		t.Error("7d, 0s, -1m and empty are not positive Go durations")
	}
	for _, value := range []string{"", "0", "1ns", "1m", "-1ns", "168h", "7d", "1s30ms", "invalid"} {
		in := &input{m: &Manifest{Backend: Backend{RateLimit: map[string]*RateLimit{"op": {Period: value}}, Auth: &Auth{AccessTokenTTL: value, MFA: &MFA{PendingTTL: value}}}}}
		if got := len(mr04Period(in)) == 0; got != positiveDuration(value) {
			t.Errorf("MFV-026 changed for %q", value)
		}
		optional := value == "" || positiveDuration(value)
		if (len(mt01TokenTTL(in)) == 0) != optional || (len(mm02Durations(in)) == 0) != optional {
			t.Errorf("optional TTL changed for %q", value)
		}
	}
}
