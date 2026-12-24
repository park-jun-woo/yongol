//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what jsonHex4 — 16진 숫자 정확히 4개(모자라면 회복 불가)
package hurl

// jsonHex4 reads exactly four hexadecimal digits.
func jsonHex4(r *reader) (int, *parseError) {
	v := 0
	for range 4 {
		d, err := nonRecoverable(r, hexDigit)
		if err != nil {
			return 0, err
		}
		v = v*16 + d
	}
	return v, nil
}
