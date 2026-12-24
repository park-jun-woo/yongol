//ff:func feature=features type=util control=sequence
//ff:what MarshalLock — Lock을 .yongol YAML로(키 정렬, 두 칸 들여쓰기, 결정적). Encode·Close는 실패할 길이 없다(근거는 주석)
package features

import (
	"bytes"

	"gopkg.in/yaml.v3"
)

// MarshalLock writes l as the text of a .yongol file. Map keys come out
// sorted, so equal locks give equal bytes.
//
// Encode and Close cannot fail here, so their errors are dropped, not lost.
// yaml.v3 fails only on (a) a writer error, and bytes.Buffer.Write always
// returns nil; (b) a value it cannot marshal or an explicit tag, and Lock
// is two map[string]string with no tags: a string that is not valid UTF-8
// is written as !!binary, every other one as a scalar
// (TestMarshalLock_AnyString); (c) an emitter event out of order, which
// the encoder itself drives. A panic that is not a yaml error (a buffer
// too large) is not caught by yaml.v3 and still reaches the caller.
func MarshalLock(l Lock) []byte {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	_ = enc.Encode(l)
	_ = enc.Close()
	return buf.Bytes()
}
