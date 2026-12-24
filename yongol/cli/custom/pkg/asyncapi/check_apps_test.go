//ff:func feature=asyncapi type=test control=sequence
//ff:what CheckApps — route_prefix를 붙인 접속 경로가 같을 때만 뒤 app의 주소에 AAV-014. nil과 클라이언트 선언은 건너뛴다
package asyncapi

import (
	"strings"
	"testing"
)

func TestCheckApps(t *testing.T) {
	doc, _ := parse("chat.yaml", []byte(baseDoc))
	other, _ := parse("feed.yaml", []byte(edited(t, "address: /ws", "address: /feed/ws")))
	docs := map[string]*Document{"chat": doc, "feed": other, "broken": nil, "broker": grammarDoc(t, "api/broker.yaml")}
	if ds := CheckApps(docs, nil); len(ds) != 0 {
		t.Errorf("different paths: %v", ds)
	}
	if ds := CheckApps(docs, map[string]string{"chat": "/feed", "feed": "/chat"}); len(ds) != 0 {
		t.Errorf("different prefixes: %v", ds)
	}
	ds := CheckApps(docs, map[string]string{"chat": "/feed/"})
	if len(ds) != 1 || ds[0].File != "feed.yaml" || diagLines(ds) != "10:14 AAV-014" || !strings.Contains(ds[0].Message, "/feed/ws of app feed") {
		t.Errorf("same path: %v", ds)
	}
}
