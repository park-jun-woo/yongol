//ff:type feature=style type=model
//ff:what sizedToken — 크기 이름 순위와 px 값이 붙은 토큰
package style

// sizedToken is a token with a T-shirt size key and a value in pixels.
type sizedToken struct {
	Token
	rank int
	px   float64
}
