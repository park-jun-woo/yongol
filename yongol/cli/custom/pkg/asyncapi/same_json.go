//ff:func feature=asyncapi type=util control=sequence
//ff:what sameJSON — 두 JSON 값이 같은가. 1과 1.0은 같고, 객체 키는 맥락 키(kebab)로 견준다
package asyncapi

import "bytes"

func sameJSON(a, b any) bool {
	return bytes.Equal(encode(contextForm(a)), encode(contextForm(b)))
}
