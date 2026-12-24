//ff:func feature=generate type=test control=iteration dimension=1
//ff:what backendApps 시험 — 계약 문서가 있는 app을 고르고 ws 서버를 가린다. 선언한 계약의 문서가 없거나, 띄울 것이 없거나(바깥 중개자 선언뿐), 패키지 이름이 겹치면 오류
package generate

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestBackendApps(t *testing.T) {
	server := &yongol.App{AsyncAPI: &asyncapi.Document{Role: asyncapi.RoleServer}}
	client := &yongol.App{AsyncAPI: &asyncapi.Document{Role: asyncapi.RoleClient}}
	command := &yongol.App{OpenCLI: &opencli.Document{}}
	for _, tc := range []struct {
		name  string
		kinds []string
		apps  map[string]*yongol.App
		all   int
		ws    int
		err   string
	}{
		{"server", []string{"asyncapi"}, map[string]*yongol.App{"a": server, "b": client, "c": {}, "d": nil}, 2, 1, ""},
		{"command and broker", []string{"opencli", "asyncapi"}, map[string]*yongol.App{"a": command, "b": client}, 2, 0, ""},
		{"broker alone", []string{"asyncapi"}, map[string]*yongol.App{"b": client}, 0, 0, "outside broker"},
		{"no document", []string{"opencli", "asyncapi"}, map[string]*yongol.App{"a": command}, 0, 0, "api/asyncapi.yaml"},
		{"same package", []string{"asyncapi"}, map[string]*yongol.App{"a-b": server, "ab": server}, 0, 0, "same Go package name"},
	} {
		eff := manifest.Resolve(&manifest.Manifest{Backend: manifest.Backend{ControllerList: tc.kinds}})
		got, err := backendApps(&yongol.Fullstack{Apps: tc.apps}, eff)
		if len(got) != tc.all || len(wsApps(got)) != tc.ws || (err == nil) != (tc.err == "") || err != nil && !strings.Contains(err.Error(), tc.err) {
			t.Errorf("%s: %v %v", tc.name, got, err)
		}
	}
}
