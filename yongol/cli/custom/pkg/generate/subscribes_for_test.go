//ff:func feature=generate type=test control=sequence
//ff:what subscribesFor·usesQueue — 카탈로그 없으면 없음, topics를 원문 순서로(메서드에 app 접두사), 발행이나 구독이 있으면 큐를 연다
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestSubscribesFor(t *testing.T) {
	if got := subscribesFor(nil, "admin"); len(got) != 0 || usesQueue(nil) {
		t.Errorf("nil catalog: %v", got)
	}
	f := &features.Document{Features: []features.Feature{
		{Ops: []features.Op{{OperationID: "A"}}},
		{Topics: []features.Topic{{Topic: "a.b", Handle: "OnB"}, {Topic: "c", Handle: "OnC"}}},
	}}
	if got := subscribesFor(f, "admin"); !reflect.DeepEqual(got, []subscribeData{{"a.b", "OnB", "AdminOnB"}, {"c", "OnC", "AdminOnC"}}) || !usesQueue(f) {
		t.Errorf("got %v", got)
	}
	if got := subscribesFor(f, ""); got[0].Method != "OnB" {
		t.Errorf("no app prefix: %v", got)
	}
	pub := &features.Document{Features: []features.Feature{{Ops: []features.Op{{OperationID: "A"}, {OperationID: "B", Publish: []features.Publish{{Topic: "x"}}}}}}}
	none := &features.Document{Features: []features.Feature{{Ops: []features.Op{{OperationID: "A"}}}}}
	if !usesQueue(pub) || usesQueue(none) {
		t.Error("usesQueue: publish opens the queue, plain ops do not")
	}
}
