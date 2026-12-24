//ff:type feature=generate type=model
//ff:what apiKeyData — API 키 생성 값(접두어, 키를 찾는 SQL, 키를 받는 op, CSRF 검사를 건너뛸 경로)
package generate

// apiKeyData fills the templates of the API keys (manifest
// backend.auth.api_key): the key prefix, the lookup query (apiKeyQuery;
// empty without the block, when a user package looks keys up), the
// operations that take a key, and, when the HTTP server checks CSRF tokens,
// their routes. Bearer says that an operation takes keys as bearer tokens.
type apiKeyData struct {
	Module string
	Prefix string
	Query  string
	Ops    []keyOpData
	Routes []keyRouteData
	Bearer bool
}
