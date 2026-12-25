//ff:type feature=manifest type=model
//ff:what Cond — 면제 조건 이름(그래프의 except 노드)
package manifest

// Cond names an exemption condition: an except node of the judgment graph.
type Cond string

// Exemption conditions (see RULES.md).
const (
	XOpenCLI  Cond = "X-OPENCLI"   // OpenAPI is not declared: HTTP authentication and Login rate limiting do not apply
	XNoCookie Cond = "X-NO-COOKIE" // no transport uses cookies
	XCookie   Cond = "X-COOKIE"    // some transport uses cookies
	XProxy    Cond = "X-PROXY"     // trusted proxies declared
	XMFAOff   Cond = "X-MFA-OFF"   // 2FA absent or disabled
	XCORSOff  Cond = "X-CORS-OFF"  // CORS middleware not emitted
	XTraceOff Cond = "X-TRACE-OFF" // tracing not enabled
	XFrontOff Cond = "X-FRONT-OFF" // frontend disabled or unsupported by the controller
	XTongmun  Cond = "X-TONGMUN"   // auth.type tongmun: no token, so no user table, claims or Login operation
)
