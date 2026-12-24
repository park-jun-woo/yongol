//ff:func feature=features type=util control=selection
//ff:what transactionValue — 생략·참·거짓을 구분하여 전달한다
package features

func transactionValue(v *bool) any {
	if v == nil {
		return nil
	}
	return *v
}
