//ff:func feature=generate type=accessor control=sequence
//ff:what mainData.UsesTLS — 리스너 가운데 하나라도 TLS인지
package generate

// UsesTLS reports whether a listener of the generated servers speaks TLS.
func (d mainData) UsesTLS() bool {
	return d.TLS != nil || d.WS != nil && d.WS.TLS != nil
}
