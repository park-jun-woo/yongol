//ff:func feature=manifest type=test control=sequence
//ff:what decoder.pos — 노드의 줄·열에 decoder의 파일 이름을 붙인 위치, 열은 바이트(여러 바이트 문자 뒤)
package manifest

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDecoderPos(t *testing.T) {
	d := &decoder{src: &Source{File: "a/manifest.yaml"}}
	got := d.pos(&yaml.Node{Line: 4, Column: 9})
	if got != (diagnostic.Pos{File: "a/manifest.yaml", Line: 4, Col: 9}) {
		t.Errorf("got %+v", got)
	}
	// yaml.v3 puts "nope" at character 22; each Hangul syllable is 3 bytes.
	_, diags := Parse("manifest.yaml", []byte("metadata: {name: 한글, nope: 1}\n"))
	expectDiags(t, diags, "MFP-003 1:26")
}
