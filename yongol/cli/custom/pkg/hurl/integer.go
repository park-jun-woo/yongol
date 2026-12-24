//ff:func feature=hurl type=parser control=sequence
//ff:what integer — 부호 있는 정수("-"와 natural)
package hurl

// integer reads an optional "-" and a natural number.
func integer(r *reader) (int64, *parseError) {
	sign := int64(1)
	if tryLiteral(r, "-") == nil {
		sign = -1
	}
	n, err := natural(r)
	if err != nil {
		return 0, err
	}
	return sign * int64(n), nil
}
