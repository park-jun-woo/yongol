//ff:func feature=features type=test control=sequence
//ff:what canonPublishes·canonTopics — 발행은 토픽 순, 구독은 handle 순 사본이고 원본 순서는 그대로, 구독 data 테이블이 used에 들고 없으면 해시에서 빠진다
package features

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCanonPublishes(t *testing.T) {
	ps := []Publish{{Topic: "b"}, {Topic: "a"}}
	if got := canonPublishes(ps); got[0].Topic != "a" || ps[0].Topic != "b" {
		t.Errorf("publishes: %+v (source %+v)", got, ps)
	}
	used := map[string]bool{}
	ts := []Topic{{Handle: "OnB", Data: map[string]CRUD{"t1": "C"}}, {Handle: "OnA"}}
	if got := canonTopics(ts, used); got[0].Handle != "OnA" || ts[0].Handle != "OnB" || !used["t1"] {
		t.Errorf("topics: %+v used %v", got, used)
	}
	b, _ := json.Marshal(canonFeatureOf(&Document{}, Feature{ID: "x", Ops: []Op{{OperationID: "A"}}}))
	if strings.Contains(string(b), "publish") || strings.Contains(string(b), "topics") {
		t.Errorf("empty publish/topics enter the hash: %s", b)
	}
	b, _ = json.Marshal(canonFeatureOf(&Document{}, Feature{ID: "x", Ops: []Op{{OperationID: "A", Publish: ps}}, Topics: ts}))
	if !strings.Contains(string(b), `"publish":[{"topic":"a"},{"topic":"b"}]`) || !strings.Contains(string(b), `"topics":[{"topic":"","handle":"OnA"}`) {
		t.Errorf("hash form: %s", b)
	}
}
