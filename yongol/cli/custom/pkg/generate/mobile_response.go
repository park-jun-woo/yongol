//ff:type feature=generate type=model
//ff:what mobileResponse — HTTP operation의 응답 하나(상태, 본문 형식)
package generate

// mobileResponse is one response of an operation. Status is the key of the
// contract ("200", "4XX", "default") and Type the media type of the body,
// "" without one.
type mobileResponse struct {
	Status string
	Type   string
}
