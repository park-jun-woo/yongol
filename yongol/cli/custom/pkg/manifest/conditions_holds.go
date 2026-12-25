//ff:func feature=manifest type=rule control=selection
//ff:what Conditions.holds — 면제 조건 하나가 성립하는지
package manifest

// holds reports whether exemption condition c is true.
func (c Conditions) holds(x Cond) bool {
	switch x {
	case XOpenCLI:
		return c.OpenCLI
	case XNoCookie:
		return c.NoCookie
	case XCookie:
		return c.Cookie
	case XProxy:
		return c.Proxy
	case XMFAOff:
		return c.MFAOff
	case XCORSOff:
		return c.CORSOff
	case XTraceOff:
		return c.TraceOff
	case XFrontOff:
		return c.FrontOff
	case XTongmun:
		return c.Tongmun
	default:
		return false
	}
}
