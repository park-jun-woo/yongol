//ff:func feature=asyncapi type=accessor control=iteration dimension=1
//ff:what Document.TakesKeys — 서버의 인증 대안에 API 키(httpApiKey)가 있는지
package asyncapi

import "slices"

// TakesKeys reports whether the server of d takes an API key
// (httpApiKey) as one of its security alternatives.
func (d *Document) TakesKeys() bool {
	for _, s := range d.Servers {
		if slices.ContainsFunc(s.Security, func(x SecurityScheme) bool { return x.Type == "httpApiKey" }) {
			return true
		}
	}
	return false
}
