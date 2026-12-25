//ff:func feature=cli type=test control=iteration dimension=1
//ff:what auditPath — 거부 메시지에 경로 원문이 없고, 개인 홈과 비슷할 뿐인 자산 경로는 통과
package cli

import (
	"strconv"
	"strings"
	"testing"
)

func TestAuditPath(t *testing.T) {
	homes := []string{"/srv/people/alice"}
	for _, name := range []string{
		`alice\b`, "alice\nb", "alice\u202egpj.exe", "alice\u2066b", "alice\u200bb", "alice\u00a0b", "alice\xff",
		"alice/.env", "alice.key", "home/alice/x", "Users/alice/x/y", "mnt/c/Users/alice/x", "root/alice",
		"srv/people/alice/x",
	} {
		err := auditPath(name, homes)
		if err == nil {
			t.Errorf("%q passed", name)
			continue
		}
		if msg := err.Error(); strings.Contains(msg, "alice") || strings.Contains(msg, strings.Trim(strconv.Quote(name), `"`)) {
			t.Errorf("%q: message shows the path: %s", name, msg)
		}
	}
	for _, name := range []string{
		".", "home", "home/index.html", "Users", "root", "root.css", "homes/a/b", "users/list/a.js", "mnt/data/x",
		"assets/home/hero/a.webp", "web/Users/list/a.js", "assets/root/a.css", "한글/빈 칸.txt",
	} {
		if err := auditPath(name, homes); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
}
