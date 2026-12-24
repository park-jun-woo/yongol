//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what ParseClientFile — ws·wss 문서를 클라이언트 계약으로 읽는다: 서버와 같은 규칙에 거절 메시지·평문의 인증서·생성 패키지의 이름을 더 본다. 다른 중개자의 문서는 틀렸어도 읽지 않는다
package asyncapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseClientFile(t *testing.T) {
	refusal := []string{
		"    x-yongol-error: rejected\n", "",
		"      rejected: {$ref: '#/components/messages/rejected'}\n", "",
	}
	for _, tc := range []struct {
		name  string
		edits []string
		want  string
		text  string
	}{
		{"client", refusal, "", ""},
		{"x-yongol-error", nil, "11:21 AAV-003", "this app is a client"},
		{"certificate over ws", append(refusal, "{type: http, scheme: bearer}", "{type: X509}"), "6:15 AAV-003", "TLS only"},
		{"certificate over wss", append(refusal, "{type: http, scheme: bearer}", "{type: X509}", "protocol: ws", "protocol: wss"), "", ""},
		{"frames", append(refusal, "type: {const: leave}", "type: {type: string}"), "27:5 AAV-011", ""},
		{"send Frames", append(refusal, "  News:", "  Frames:"), "28:3 AAV-008", "Frames, Init"},
		{"receive Frames", append(refusal, "  Leave:", "  Frames:"), "", ""},
		{"upper case", append(refusal, "protocol: ws", "protocol: WS"), "6:15 AAV-003", "names no protocol"},
		{"broken YAML", []string{"asyncapi: 3.1.0", "asyncapi: ["}, "2:0 AAP-002", ""},
		{"another broker", []string{"protocol: ws", "protocol: kafka"}, "none", ""},
		{"another broker of another version", []string{"protocol: ws", "protocol: kafka", "3.1.0", "2.6.0"}, "none", ""},
		{"another version", []string{"3.1.0", "3.0.0"}, "1:11 AAP-006", ""},
	} {
		path := filepath.Join(t.TempDir(), "a.yaml")
		if err := os.WriteFile(path, []byte(edited(t, tc.edits...)), 0o600); err != nil {
			t.Fatal(err)
		}
		d, ds := ParseClientFile(path)
		got := diagLines(ds)
		if d == nil && len(ds) == 0 {
			got = "none"
		}
		if got != tc.want || len(ds) > 0 && !strings.Contains(ds[0].Message, tc.text) {
			t.Errorf("%s: got %q, want %q (%v)", tc.name, got, tc.want, ds)
		}
		if d != nil && (!d.IsSocketClient() || d.IsServer() || !d.HasMessages() || d.Servers[0].Security == nil || d.Channels[0].Frames == nil) {
			t.Errorf("%s: %+v", tc.name, d)
		}
	}
	if _, ds := ParseClientFile(t.TempDir()); diagLines(ds) == "" || ds[0].Code != CodeRead {
		t.Errorf("a folder: %v", ds)
	}
}
