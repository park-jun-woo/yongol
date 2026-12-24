//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what reservedRoot — 예약 루트 다섯은 참, 대소문자·복수형·빈 값·다른 키는 거짓
package tgmo

import "testing"

func TestReservedRoot(t *testing.T) {
	for key, want := range map[string]bool{
		"request": true, "query": true, "current-claim": true, "client": true, "message": true,
		"Request": false, "requests": false, "current_claim": false, "": false, "logs": false,
	} {
		if got := reservedRoot(key); got != want {
			t.Errorf("reservedRoot(%q) = %v, want %v", key, got, want)
		}
	}
}
