//ff:func feature=manifest type=rule control=sequence
//ff:what conditionsOf — 원문 스위치와 전송 방식으로 TANGDOWN 면제 사안을 판정한다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

func conditionsOf(in *input) Conditions {
	b := in.m.Backend
	observations := map[string]any{"controllers": in.e.Controllers, "mfaDeclared": b.Auth != nil && b.Auth.MFA != nil}
	if b.Auth != nil {
		observations["authType"] = b.Auth.Type
	}
	if b.HTTP != nil {
		observations["trustedProxies"] = b.HTTP.TrustedProxies
	}
	if b.Auth != nil && b.Auth.MFA != nil && b.Auth.MFA.Enabled != nil {
		observations["mfa"] = *b.Auth.MFA.Enabled
	}
	if b.CORS != nil && b.CORS.Enabled != nil {
		observations["cors"] = *b.CORS.Enabled
	}
	if o := b.Observability; o != nil && o.Tracing != nil && o.Tracing.Enabled != nil {
		observations["tracing"] = *o.Tracing.Enabled
	}
	if f := in.m.Frontend; f != nil && f.Enabled != nil {
		observations["frontend"] = *f.Enabled
	}
	cookie, noCookie := usesCookies(in.e.Transports)
	return Conditions{
		OpenCLI:  manifestCase(policy.CheckingXOPENCLI, observations),
		NoCookie: noCookie,
		Cookie:   cookie,
		Proxy:    manifestCase(policy.CheckingXPROXY, observations),
		MFAOff:   manifestCase(policy.CheckingXMFAOFF, observations),
		CORSOff:  manifestCase(policy.CheckingXCORSOFF, observations),
		TraceOff: manifestCase(policy.CheckingXTRACEOFF, observations),
		FrontOff: manifestCase(policy.CheckingXFRONTOFF, observations),
		Tongmun:  manifestCase(policy.CheckingXTONGMUN, observations),
	}
}
