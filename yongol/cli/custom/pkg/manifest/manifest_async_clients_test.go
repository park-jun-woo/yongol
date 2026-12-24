//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Manifest.AsyncClients — asyncapi를 열지 않는 백엔드만 참. 선언했거나 backend.ws가 있거나 backend를 읽지 못했으면 거짓
package manifest

import "testing"

func TestManifestAsyncClients(t *testing.T) {
	for name, tc := range map[string]struct {
		m    *Manifest
		want bool
	}{
		"nil":        {nil, false},
		"unread":     {&Manifest{}, false},
		"default":    {&Manifest{Backend: Backend{Module: "m"}}, true},
		"opencli":    {&Manifest{Backend: Backend{Module: "m", Controller: ControllerOpenCLI}}, true},
		"asyncapi":   {&Manifest{Backend: Backend{Module: "m", Controller: ControllerAsyncAPI}}, false},
		"list":       {&Manifest{Backend: Backend{Module: "m", ControllerList: []string{ControllerOpenCLI, ControllerAsyncAPI}}}, false},
		"backend.ws": {&Manifest{Backend: Backend{Module: "m", Controller: ControllerOpenCLI, WS: &WS{Port: 8443}}}, false},
	} {
		if got := tc.m.AsyncClients(); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
