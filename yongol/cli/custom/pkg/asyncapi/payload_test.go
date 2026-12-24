//ff:func feature=asyncapi type=test control=sequence
//ff:what Payload — 속성의 이름·맥락 키·필수·형·format·const·위치($ref는 가리키는 스키마로)와 correlationId 속성
package asyncapi

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPayload(t *testing.T) {
	doc, ds := parse("a.yaml", []byte(baseDoc))
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	join, leave := doc.Receives()[0].Message(), doc.Receives()[1].Message()
	if join.CorrelationID.Property != "id" || join.CorrelationID.Pos != (diagnostic.Pos{File: "a.yaml", Line: 45, Col: 33}) || leave.CorrelationID != nil {
		t.Errorf("correlation ids %+v %+v", join.CorrelationID, leave.CorrelationID)
	}
	kind, room := join.Payload.Property("type"), join.Payload.Property("room")
	if !kind.Required || string(kind.Const) != `"join"` || kind.Types != nil || join.Payload.Property("none") != nil {
		t.Errorf("type %+v", kind)
	}
	if !room.Required || !slices.Equal(room.Types, []string{"string"}) || room.Const != nil || room.Pos != (diagnostic.Pos{File: "a.yaml", Line: 52, Col: 11}) {
		t.Errorf("room %+v", room)
	}
	at := leave.Payload.Property("joinedAt")
	if at.Key != "joined-at" || at.Required || !slices.Equal(at.Types, []string{"string", "null"}) || at.Format != "date-time" {
		t.Errorf("joinedAt %+v", at)
	}
}
