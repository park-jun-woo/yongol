//ff:type feature=openapi type=model
//ff:what KeyUse — operation 하나가 API 키를 어떻게 받는지(키 헤더, 권한 대안, 토큰도 받는지, 다른 스킴과 묶였는지, 키로 읽지 않는 apiKey 스킴)
package openapi

// KeyUse is what the effective security of one operation says about API
// keys. Headers are the headers a key is read from, in the order written;
// none means the operation takes no key. Scopes has one entry for each
// alternative with a key: the scopes the key needs, all of them. Token
// says that another alternative takes a token. Mixed says that a key
// scheme is required together with another scheme. Ignored names the
// apiKey schemes that open nothing to a key (ignoredKeys).
type KeyUse struct {
	Headers []string
	Scopes  [][]string
	Token   bool
	Mixed   bool
	Ignored []string
}
