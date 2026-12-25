//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateReceives 시험 — ws 서버 app만, receive마다 다리 파일; 만든 코드를 컴파일하고 실행한다(답, 업무 거절, 내부 오류, 트랜잭션 되돌림, 업무 없음, 답에 담은 원문); ws 서버가 없으면 아무것도 쓰지 않는다
package generate

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateReceives(t *testing.T) {
	specs := writeTree(t, map[string]string{
		"chat-room/api/asyncapi.yaml":     receiveAsyncAPI,
		"chat-room/services/room/Join.md": receiveJoin,
		"chat-room/services/room/Say.md":  receiveSay,
		"tool/api/asyncapi.yaml":          receiveBroker,
	})
	backend := writeTree(t, receiveStubs)
	var apps []backendApp
	for _, name := range []string{"chat-room", "tool"} {
		doc, ds := asyncapi.ParseFile(filepath.Join(specs, name, "api", "asyncapi.yaml"))
		set, more := tangdown.ParseDir(filepath.Join(specs, name), "ko")
		if ds = append(ds, more...); len(ds) > 0 {
			t.Fatal(ds)
		}
		apps = append(apps, backendApp{Name: name, Pkg: appPkg(name), App: &yongol.App{AsyncAPI: doc, Services: set}})
	}
	apps[0].App.Features = &features.Document{Features: []features.Feature{{Ops: []features.Op{{OperationID: "Join", Diagnostics: []features.DiagnosticEntry{{Code: "JN-1", Severity: "check", Summary: "s", Message: "m"}}}}}}}
	if err := renderTemplate("go.mod.tmpl", filepath.Join(backend, "go.mod"), goModData{Module: "m", Tangdown: true, Client: true, Replaces: replacesFor(true)}); err != nil {
		t.Fatal(err)
	}
	if err := renderTemplate("convert.go.tmpl", filepath.Join(backend, "internal", "convert", "convert.go"), nil); err != nil {
		t.Fatal(err)
	}
	// Of a client: its frames need no connection.
	if err := generateAsyncRuntime(filepath.Join(backend, "internal", "async"), "m", true); err != nil {
		t.Fatal(err)
	}
	if _, err := generateAppFlows(apps, specs, backend, "m", true, map[string]bool{"UserCreate": true}); err != nil {
		t.Fatal(err)
	}
	if err := generateService(backend, "m", apps); err != nil {
		t.Fatal(err)
	}
	if err := generateReceives(backend, "m", apps); err != nil {
		t.Fatal(err)
	}
	service := readTree(t, filepath.Join(backend, "internal", "service"))
	want := []string{"receive.go", "receive_chatroom_Join_ws.go", "receive_chatroom_Say_ws.go", "receive_chatroom_Test_ws.go", "receive_test.go", "server.go"}
	if got := slices.Sorted(maps.Keys(service)); !slices.Equal(got, want) {
		t.Errorf("files: %v", got)
	}
	join, say := service["receive_chatroom_Join_ws.go"], service["receive_chatroom_Say_ws.go"]
	if !strings.Contains(join, `["catalog"] = "- code: JN-1`) || !strings.Contains(join, "model.Tx(") || strings.Contains(say, "model") || strings.Contains(say, "catalog") {
		t.Errorf("Join:\n%s\nSay:\n%s", join, say)
	}
	if err := generateReceives(writeTree(t, map[string]string{"internal/service": "x"}), "m", apps); err == nil {
		t.Error("receive.go: want a write error")
	}
	if err := generateReceives(writeTree(t, map[string]string{"internal/service/receive_chatroom_Join_ws.go/x": "x"}), "m", apps); err == nil {
		t.Error("operation file: want a write error")
	}
	none := t.TempDir()
	if err := generateReceives(none, "m", apps[1:]); err != nil || len(readTree(t, none)) != 0 {
		t.Errorf("no server: %v %v", err, readTree(t, none))
	}
	if testing.Short() {
		return
	}
	run := exec.Command("go", "test", "-mod=mod", "./internal/service")
	run.Dir = backend
	run.Env = append(os.Environ(), "GOWORK=off")
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
