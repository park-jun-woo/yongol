//ff:type feature=generate type=model
//ff:what tongmunData — 통문 뒤의 서버가 쓰는 값(manifest backend.auth.type: tongmun): 서비스 목록 헤더도 받는 op
package generate

// tongmunData fills templates/tongmun.go.tmpl. ServicesOps are the
// operations of every app that declare the header X-Tongmun-Services.
type tongmunData struct {
	ServicesOps []string
}
