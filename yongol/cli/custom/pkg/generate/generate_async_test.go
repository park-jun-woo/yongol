//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateAsync — 공용 런타임과 app 패키지의 파일, 드러내는 Funcs, 메시지 인자. ws 문서가 없으면 쓰지 않고, 쓰기 실패는 오류
package generate

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestGenerateAsync(t *testing.T) {
	dir := t.TempDir()
	if err := generateAsync(dir, "m", []backendApp{{Name: "web", Pkg: "web", App: &yongol.App{}}}); err != nil {
		t.Fatal(err)
	}
	if got := readTree(t, dir); len(got) != 0 {
		t.Errorf("no AsyncAPI server document, but wrote %v", got)
	}
	if err := generateAsync(dir, "m", []backendApp{asyncApp(t)}); err != nil {
		t.Fatal(err)
	}
	got := readTree(t, dir)
	for name, want := range map[string]string{
		"internal/async/async.go":      "type Handler func(ctx context.Context, call Call) (map[string]any, error)",
		"internal/async/hub.go":        "func NewHub(channels []*Channel, sends map[string]*Message) *Hub",
		"internal/async/connection.go": "websocket.StatusMessageTooBig",
		"internal/async/message.go":    "func NewMessage(",
		"internal/async/frame.go":      "func distinct(",
		"internal/async/outbox.go":     "func Hold(",
		"internal/async/names.go":      "func (m *Message) rename(",
		"internal/async/chat/chat.go":  "async.NewMessage(\"join\", \"request_id\", `{\"type\":\"join\",\"version\":1}`, `{\"definitions\":",
	} {
		if !strings.Contains(got[name], want) {
			t.Errorf("%s: want %q in\n%s", name, want, got[name])
		}
	}
	if len(got) != 8 {
		t.Errorf("wrote %d files, want 8", len(got))
	}
	pkgs, _ := custom.ParseDir(filepath.Join(dir, "internal", "async", "chat"))
	if len(pkgs) != 1 || len(pkgs[0].Funcs) != 1 || pkgs[0].Funcs[0].Name != "Notice" || pkgs[0].Funcs[0].Kind != custom.KindDo || strings.Join(pkgs[0].Funcs[0].In, " ") != "to payload" || strings.Join(pkgs[0].Funcs[0].Out, " ") != "sent" {
		t.Errorf("Funcs: %+v", pkgs)
	}
	for _, blocked := range []string{"internal/async", "internal/async/chat"} {
		if err := generateAsync(writeTree(t, map[string]string{blocked: "x"}), "m", []backendApp{asyncApp(t)}); err == nil {
			t.Errorf("%s is a file: want a write error", blocked)
		}
	}
}
