//ff:func feature=tangdown type=accessor control=iteration dimension=1
//ff:what MissingMFACalls — 2단계 로그인에 꼭 필요한 yongol/mfa의 do 가운데 어느 app의 어느 업무도 부르지 않는 것(mfaFlow 순)
package tangdown

import "maps"

// mfaFlow are the functions of yongol/mfa without which two-factor login
// is not complete: the login step, enrollment, the code and the way back
// in without the authenticator app.
var mfaFlow = []string{"Next", "Start", "Confirm", "Verify", "UseBackupCode"}

// MissingMFACalls returns the functions of mfaFlow that no endpoint of the
// services sets (one per app) calls.
func MissingMFACalls(sets []*Set) []string {
	called := map[string]bool{}
	for _, s := range sets {
		maps.Copy(called, s.mfaCalls())
	}
	var out []string
	for _, name := range mfaFlow {
		if !called[name] {
			out = append(out, name)
		}
	}
	return out
}
