//ff:func feature=asyncapi type=util control=sequence
//ff:what encode — JSON 값을 한 줄로 직렬화(키는 이름 순, HTML 문자는 그대로)
package asyncapi

import (
	"bytes"
	"encoding/json"
)

// encode writes v, a value built by toJSON or bundle, which always encodes.
func encode(v any) json.RawMessage {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	return bytes.TrimSpace(b.Bytes())
}
