//ff:type feature=generate type=model
//ff:what httpPolicy — 생성 서버의 요청 한도와 브라우저 정책
package generate

type httpPolicy struct {
	Headers                 map[string]string
	Body, Multipart, Header int64
	Overrides               map[string][2]int64
	CSRF                    bool
	Cookie, TokenHeader     string
	Age                     int
	Exempt                  map[string]bool
	Access, Refresh         string
	SameSite                int
}
