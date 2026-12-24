//ff:func feature=manifest type=test control=sequence
//ff:what decoder.advise — 노드 위치에 안내가 붙은 check 수준 진단을 더하고, report는 안내 없이 같은 길로 간다
package manifest

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDecoderAdvise(t *testing.T) {
	d := &decoder{src: &Source{File: "x.yaml"}}
	d.advise(&yaml.Node{Line: 4, Column: 3}, CodeUnknownKey, "gone", "use style.css")
	d.report(&yaml.Node{Line: 5, Column: 1}, CodeType, "plain")
	expectDiags(t, d.diags, "MFP-003 4:3", "MFP-004 5:1")
	if d.diags[0].Advice != "use style.css" || d.diags[0].Level != diagnostic.LevelCheck || d.diags[0].Message != "gone" || d.diags[1].Advice != "" {
		t.Errorf("got %+v", d.diags)
	}
}
