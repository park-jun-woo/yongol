//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what Channel.Frames — 통문 규격에서 receive마다 서명은 type 하나다(모두 같은 version은 들지 않는다)
package asyncapi

import (
	"slices"
	"testing"
)

func TestFrames(t *testing.T) {
	doc := grammarDoc(t, "api/tongmun.yaml")
	var got []string
	for i, f := range doc.Channels[0].Frames {
		if f.Operation != doc.Receives()[i] || f.Message != f.Operation.Message() {
			t.Errorf("frame %d is out of order: %s", i, f.Operation.Key)
		}
		for _, p := range f.Signature {
			got = append(got, p.Name+"="+string(p.Const))
		}
	}
	if want := []string{`type="register"`, `type="unregister"`, `type="publish"`, `type="ack"`}; !slices.Equal(got, want) {
		t.Errorf("signatures %v, want %v", got, want)
	}
}
