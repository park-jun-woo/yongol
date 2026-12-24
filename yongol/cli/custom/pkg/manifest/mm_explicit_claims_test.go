//ff:func feature=manifest type=test control=sequence
//ff:what mmExplicitClaims — 빈 값·선언된 키는 통과, 모르는 키는 그 mfa.*_claim에서 걸린다
package manifest

import (
	"testing"
)

func TestMmExplicitClaims(t *testing.T) {
	a := &Auth{Claims: map[string]Claim{"ID": {Key: "sub"}}}
	expectFindings(t, mmExplicitClaims(a, &MFA{UserIDClaim: "sub", AccountClaim: "acct"}), "backend.auth.mfa.account_claim")
}
