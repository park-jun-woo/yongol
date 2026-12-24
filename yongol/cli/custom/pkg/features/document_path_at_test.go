//ff:func feature=features type=test control=sequence
//ff:what Document.PathAt — 계약 하나면 그 문의 path 하나, 복합이면 문마다의 path, 나가지 않는 문은 false
package features

import "testing"

func TestDocumentPathAt(t *testing.T) {
	both := Op{Path: "tool a", PathList: []string{"tool a", "GET /a"}}
	cli := Op{Path: "tool b"}
	d := &Document{Mode: ModeMixed}
	if p, ok := d.PathAt(both, DoorHTTP); !ok || p != "GET /a" {
		t.Errorf("http: %q %v", p, ok)
	}
	if p, ok := d.PathAt(both, DoorCLI); !ok || p != "tool a" {
		t.Errorf("cli: %q %v", p, ok)
	}
	if p, ok := d.PathAt(cli, DoorHTTP); ok || p != "" {
		t.Errorf("no route: %q %v", p, ok)
	}
	ws := Op{Path: "RECEIVE /ws", PathList: []string{"RECEIVE /ws", "tool c"}}
	if p, ok := d.PathAt(ws, DoorWS); !ok || p != "RECEIVE /ws" {
		t.Errorf("ws: %q %v", p, ok)
	}
	if p, ok := d.PathAt(ws, DoorHTTP); ok || p != "" {
		t.Errorf("a message is not a route: %q %v", p, ok)
	}
	d.Mode = ModeCLI
	if _, ok := d.PathAt(cli, DoorHTTP); ok {
		t.Error("opencli alone has no route")
	}
	d.Mode = ModeHTTP
	if p, ok := d.PathAt(cli, DoorHTTP); !ok || p != "tool b" {
		t.Errorf("openapi alone: %q %v", p, ok)
	}
}
