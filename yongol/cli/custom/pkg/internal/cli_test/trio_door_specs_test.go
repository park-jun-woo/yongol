//ff:type feature=cli type=test-helper
//ff:what trioDoor — "mutual TLS"에 접속을 스스로 판정하는 custom/pkg/door를 더하는 고침: 실행 때 정하는 주소와 방식(OnListen), 업그레이드 전 판정(OnUpgrade), 거절 code(OnRefuse), 새 접속이 옛 접속을 닫기
package cli_test

import "slices"

// trioDoor are edits for trioTree: the package door registers its functions
// before the servers run.
var trioDoor = slices.Concat(trioMutual, []string{
	"hub/services/room/Join.md", `맥락["client"]["cert-uri"]`, `맥락["client"]["instance"]`,
	"hub/services/room/Serve.md", "- ~서버~ 는 ~yongol/serve~ 에서 참조한다\n", "- ~서버~ 는 ~yongol/serve~ 에서 참조한다\n- ~문~ 은 ~consumer/pkg/door~ 에서 참조한다\n",
	"hub/services/room/Serve.md", "  1. ~서버~.~Run~ 한다", "  1. ~문~.~Open~ 한다\n  2. ~서버~.~Run~ 한다",
	"hub/custom/pkg/door/door.go", "", `package door

import (
	"net/http"
	"net/url"
	"os"
	"sync"

	"github.com/tangine/tangine/go/pkg/tangine"

	"example.org/trio/internal/async"
	"example.org/trio/internal/async/hub"
	"example.org/trio/internal/serve"
)

var (
	mu   sync.Mutex
	live = map[string]string{} // connection by instance
)

// Open registers how clients come in. DOOR_URL, when set, is ws://IP:port.
func Open(tangine.Context, tangine.Backing) error {
	serve.OnListen(func(l *serve.Listener) error {
		u, err := url.Parse(os.Getenv("DOOR_URL"))
		if err != nil || u.Host == "" {
			return err
		}
		if l.Name == "http" {
			l.Closed = true
			return nil
		}
		l.Addr, l.Plain = u.Host, true
		return nil
	})
	if os.Getenv("DOOR_OPEN") != "" {
		return nil
	}
	hub.Hub.OnUpgrade(func(r *http.Request, client map[string]any) error {
		bearer := r.Header.Get("Authorization")
		switch {
		case r.Header.Get("Origin") != "":
			return &async.Refusal{Status: 403, Code: "origin"}
		case r.TLS != nil && bearer == "" && client["cert-uri"] == "urn:trio:peer":
			client["instance"] = "office"
		case r.TLS == nil && bearer == "Bearer office":
			client["instance"] = "office"
		default:
			return &async.Refusal{Status: 401, Code: "unauthorized"}
		}
		return nil
	})
	hub.Hub.OnRefuse(func(_ async.Client, r async.Refusal) *async.Refusal {
		if r.Status == 400 && r.Code == "" {
			r.Code = "malformed"
		}
		return &r
	})
	hub.Hub.OnOpen(func(c async.Client) {
		mu.Lock()
		defer mu.Unlock()
		instance := c.Facts["instance"].(string)
		hub.Hub.Close(live[instance], 4000, "Replaced")
		live[instance] = c.ID
	})
	return nil
}

var Funcs = tangine.Registry{"Open": {Fn: Open, Usage: ""}}
`,
})
