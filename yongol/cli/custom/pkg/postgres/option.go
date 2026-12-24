//ff:type feature=postgres type=model
//ff:what option — 모델에 담지 않는 절이 쓰였는지와 그 이름
package postgres

// option is a clause the model does not represent: set tells whether the
// input used it, name how to call it in the diagnostic.
type option struct {
	set  bool
	name string
}
