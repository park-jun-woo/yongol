//ff:type feature=generate type=model
//ff:what mobileParam — HTTP operation의 매개변수 하나(이름, 자리 path·query·header, 형, 필수 여부)
package generate

// mobileParam is one parameter of an operation: In is path, query or
// header and Type is string, integer, number or boolean.
type mobileParam struct {
	Name     string
	In       string
	Type     string
	Required bool
}
