//ff:func feature=manifest type=test control=sequence
//ff:what resolveTransports — auth 없으면 비어 있고, 있으면 백엔드 다음 app 이름 순
package manifest

import "testing"

func TestResolveTransports(t *testing.T) {
	if ts := resolveTransports("", map[string]*App{"a": {}}); ts != nil {
		t.Errorf("without auth: %+v", ts)
	}
	ts := resolveTransports(ModeCookie, nil)
	if len(ts) != 1 || ts[0] != (Transport{Path: "backend.auth.mode", Mode: ModeCookie}) {
		t.Errorf("no apps: %+v", ts)
	}
	ts = resolveTransports(ModeCookie, map[string]*App{
		"zeta":  {AuthMode: ModeBearer},
		"alpha": nil,
		"mid":   {},
	})
	want := []Transport{
		{Path: "backend.auth.mode", Mode: ModeCookie},
		{Path: "alpha.auth_mode", Mode: ModeCookie},
		{Path: "mid.auth_mode", Mode: ModeCookie},
		{Path: "zeta.auth_mode", Mode: ModeBearer},
	}
	if len(ts) != len(want) {
		t.Fatalf("got %+v", ts)
	}
	if ts[0] != want[0] || ts[1] != want[1] || ts[2] != want[2] || ts[3] != want[3] {
		t.Errorf("got %+v, want %+v", ts, want)
	}
}
