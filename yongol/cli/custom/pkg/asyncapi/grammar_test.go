//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예(ok 블록)가 모두 진단 없이 읽히고, 서버 문서와 다른 중개자의 선언이 다 있고, WebSocket 클라이언트의 예는 클라이언트의 규칙도 지킨다
package asyncapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGrammar(t *testing.T) {
	roles := map[Role]int{}
	for name := range okBlocks(Grammar) {
		roles[grammarDoc(t, name).Role]++
	}
	if roles[RoleServer] < 2 || roles[RoleClient] < 1 {
		t.Errorf("roles of the ok blocks: %v", roles)
	}
	path := filepath.Join(t.TempDir(), "asyncapi.yaml")
	if err := os.WriteFile(path, []byte(okBlocks(Grammar)["api/client.yaml"]), 0o600); err != nil {
		t.Fatal(err)
	}
	if doc, ds := ParseClientFile(path); !doc.IsSocketClient() || len(ds) > 0 {
		t.Errorf("api/client.yaml: %v", ds)
	}
}
