//ff:func feature=orchestrator type=test control=iteration dimension=1
//ff:what TestPathMode — RECEIVE path가 있는 카탈로그는 asyncapi를 선언하지 않은 프로젝트에서도 꼴로 가른다. backend.ws가 있거나 RECEIVE가 없으면 계약 하나의 방식 그대로다
package yongol

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestPathMode(t *testing.T) {
	catalog := func(path string) *features.Document {
		return &features.Document{Features: []features.Feature{{Ops: []features.Op{{OperationID: "A", Path: path}}}}}
	}
	cli := manifest.Backend{Module: "m", Controller: manifest.ControllerOpenCLI}
	meant := cli
	meant.WS = &manifest.WS{Port: 8443}
	for _, c := range []struct {
		backend manifest.Backend
		path    string
		want    features.Mode
	}{
		{cli, "tool say", features.ModeCLI},
		{cli, "RECEIVE /ws", features.ModeMixed},
		{meant, "RECEIVE /ws", features.ModeCLI},
		{manifest.Backend{Module: "m"}, "GET /ws", features.ModeHTTP},
	} {
		if got := PathMode(&manifest.Manifest{Backend: c.backend}, catalog(c.path)); got != c.want {
			t.Errorf("%s: %v, want %v", c.path, got, c.want)
		}
	}
}
