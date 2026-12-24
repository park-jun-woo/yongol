//ff:type feature=generate type=model
//ff:what keyOpData — API 키를 받는 op 하나(이름, 키 헤더, 권한 대안의 Go 식, 토큰도 받는지)
package generate

// keyOpData is one operation that takes API keys. Scopes is the Go
// expression of its alternatives: a key needs every scope of one of them.
type keyOpData struct {
	ID     string
	Header string
	Scopes string
	Token  bool
}
