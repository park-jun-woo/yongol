//ff:func feature=orchestrator type=util control=sequence
//ff:what mfaHost — TANGDOWN이 yongol/mfa로 부르는 생성 패키지 internal/mfa의 Funcs(2단계 인증의 do 일곱)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

// mfaHost describes the generated package internal/mfa before it exists,
// as custom.ParseDir would read its Funcs: the dos of two-factor login
// (templates/mfa.go.tmpl has the same registry).
func mfaHost() custom.Package {
	do := func(name string, in, out []string) custom.Func {
		return custom.Func{Name: name, Kind: custom.KindDo, In: in, Out: out, UsageKnown: true}
	}
	claims, code := []string{"claims"}, []string{"claims", "code"}
	return custom.Package{
		Path: tangdown.PathMFA,
		Name: "mfa",
		Funcs: []custom.Func{
			do("Next", claims, []string{"next", "token"}),
			do("Start", claims, []string{"enabled", "secret", "otpauth-uri"}),
			do("Confirm", code, []string{"failed", "backup-codes", "claims"}),
			do("Verify", code, []string{"failed", "claims"}),
			do("UseBackupCode", code, []string{"failed", "claims"}),
			do("RegenerateBackupCodes", claims, []string{"backup-codes"}),
			do("Disable", claims, nil),
		},
	}
}
