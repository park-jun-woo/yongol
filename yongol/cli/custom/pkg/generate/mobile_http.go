//ff:type feature=generate type=model
//ff:what mobileHTTP — 모바일 앱이 부르는 HTTP operation 하나(메서드, route_prefix를 붙인 경로, 요청 본문 형식, 매개변수, 응답, Bearer 인증)
package generate

// mobileHTTP is one OpenAPI operation as the app calls it. Path is the
// route prefix and the path template ({name} marks a path parameter).
// Request is the media type of the body, "" without one, and Required says
// that the body must be sent. Bearer asks for an Authorization: Bearer
// header.
type mobileHTTP struct {
	ID        string
	Method    string
	Path      string
	Request   string
	Required  bool
	Params    []mobileParam
	Responses []mobileResponse
	Bearer    bool
}
