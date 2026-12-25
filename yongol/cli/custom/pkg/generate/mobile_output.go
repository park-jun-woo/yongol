//ff:type feature=generate type=model
//ff:what mobileOutput — 생성할 모바일 프로젝트 하나(플랫폼, 생성 값, 복사할 사용자 소스)
package generate

// mobileOutput is one mobile project to write: the platform (android or
// ios), its values and the user sources by slash path.
type mobileOutput struct {
	Target string
	Data   mobileData
	Files  map[string][]byte
}
