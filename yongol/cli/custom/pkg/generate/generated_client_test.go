//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 바깥 WebSocket 서버의 클라이언트를 생성해 가짜 중개자(상호 TLS)와 실제로 주고받는다(testdata/client_e2e.go.txt) — 답·먼저 보내기·확인, 틀린 프레임과 거절. HTTP 서버와 함께인 프로젝트도 빌드된다. 전송 코드는 없고 Funcs는 검사용 목록과 같다
package generate

import (
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestGeneratedClient(t *testing.T) {
	if testing.Short() {
		t.Skip("runs a generated client")
	}
	fs, arts := clientFullstack(t)
	if err := Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	backend := filepath.Join(arts, "backend")
	files := readTree(t, filepath.Join(backend, "internal", "async"))
	if got := slices.Sorted(maps.Keys(files)); !slices.Equal(got, []string{"async.go", "contract.go", "frame.go", "message.go", "names.go", "worker/worker.go"}) {
		t.Errorf("internal/async: %v", got)
	}
	for name, src := range files {
		if strings.Contains(src, "coder/websocket") {
			t.Errorf("%s holds a transport", name)
		}
	}
	pkgs, _ := custom.ParseDir(filepath.Join(backend, "internal", "async", "worker"))
	hosts := fs.Apps["worker"].Hosts(nil)
	same := func(a, b custom.Func) bool {
		return a.Name == b.Name && a.Kind == b.Kind && slices.Equal(a.In, b.In) && slices.Equal(a.Out, b.Out)
	}
	if len(pkgs) != 1 || len(hosts) != 1 || hosts[0].Path != tangdown.PathAsync || !slices.EqualFunc(pkgs[0].Funcs, hosts[0].Funcs, same) {
		t.Errorf("generated Funcs %+v, checked as %+v", pkgs, hosts)
	}
	placeFile(t, "client_e2e.go.txt", filepath.Join(backend, "e2e_test.go"))
	goIn(t, backend, nil, "vet", "-mod=mod", "./...")
	goIn(t, backend, nil, "test", "-mod=mod", "-count=1", ".")

	if _, err := exec.LookPath("oapi-codegen"); err != nil {
		t.Skip("oapi-codegen not on PATH")
	}
	fs, arts = clientFullstack(t, "manifest.yaml", "controller: opencli", "controller: [openapi, opencli]",
		"worker/api/openapi.yaml", "", "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /health:\n    get:\n      operationId: Health\n      security: []\n      responses:\n        \"204\": {description: ok}\n",
		"worker/features.yaml", "      - {op: Serve,", "      - {op: Health, path: GET /health, desc: 살아 있는지 답한다, public: true}\n      - {op: Serve,")
	if err := Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	goIn(t, filepath.Join(arts, "backend"), nil, "vet", "-mod=mod", "./...")
}
