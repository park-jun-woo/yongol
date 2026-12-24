//ff:func feature=features type=test control=sequence
//ff:what decoder.report — 노드 위치에 check 수준 진단을 차례로 더한다
package features

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDecoderReport(t *testing.T) {
	d := &decoder{src: &Source{File: "x.yaml"}}
	d.report(&yaml.Node{Line: 2, Column: 3}, CodeUnknownKey, "first")
	d.report(&yaml.Node{Line: 5, Column: 1}, CodeType, "second")
	expectDiags(t, d.diags, "FTP-003 2:3", "FTP-004 5:1")
	expectMessage(t, d.diags, 1, "second")
	if d.diags[0].Level != diagnostic.LevelCheck || d.diags[1].Level != diagnostic.LevelCheck || d.diags[1].File != "x.yaml" {
		t.Errorf("got %+v", d.diags)
	}
}
