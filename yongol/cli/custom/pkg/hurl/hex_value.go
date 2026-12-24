//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what hexValue — 16진 숫자 하나 이상을 읽어 값으로(첫 숫자가 없으면 회복 불가)
package hurl

// hexValue reads one or more hexadecimal digits and returns their value.
// Without a first digit it fails non-recoverably. The value wraps around at
// 32 bits as the u32 of hurl_core does ("100000041" is 0x41).
func hexValue(r *reader) (int, *parseError) {
	v, err := nonRecoverable(r, hexDigit)
	if err != nil {
		return 0, err
	}
	for {
		start := r.idx
		d, err := hexDigit(r)
		if err != nil {
			r.idx = start
			return v, nil
		}
		v = int(uint32(v*16 + d))
	}
}
