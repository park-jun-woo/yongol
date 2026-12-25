//ff:type feature=generate type=model
//ff:what mobileData — 모바일 앱 하나의 생성 값(이름, 앱 식별자, 기준 주소, 버전, HTTP 호출, WebSocket 메시지, 사용자 소스)
package generate

// mobileData is what the Android and iOS generators read of one app. Custom
// lists, sorted, the slash paths of the user sources copied to custom/ of
// the generated project; it differs between the targets of one app.
type mobileData struct {
	Name          string
	ApplicationID string
	Origin        string
	Version       string
	HTTP          []mobileHTTP
	WS            []mobileWS
	Custom        []string
}
