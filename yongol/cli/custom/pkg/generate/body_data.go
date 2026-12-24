//ff:type feature=generate type=model
//ff:what bodyData — 요청 검증과 본문 읽기 템플릿의 값(패키지 이름, 본문이 나눠 쓰는 메모리 자리)
package generate

// bodyData fills validate_request.go.tmpl and request_body.go.tmpl: the
// package they are in and the room, in bytes, all request bodies share, as
// received and as decoded values.
type bodyData struct {
	Package string
	Raw     int64
	Values  int64
}
