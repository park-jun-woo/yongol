//ff:func feature=asyncapi type=test control=sequence
//ff:what Document — 통문 규격 문서의 접근자: 역할, receive·send 순서, 메시지와 답, 거절 메시지, 인증, 위치
package asyncapi

import (
	"slices"
	"testing"
)

func TestDocument(t *testing.T) {
	doc := grammarDoc(t, "api/tongmun.yaml")
	if !doc.IsServer() || doc.Version != "3.1.0" || doc.Info.Title != "tongmun" || doc.Info.Version != "1" || doc.Pos.Line != 1 {
		t.Errorf("document %+v", doc)
	}
	s := doc.Servers[0]
	if len(doc.Servers) != 1 || s.Key != "main" || s.Host != "127.0.0.1:8443" || s.Protocol != "wss" || s.Pos.Line != 5 || s.ProtocolPos.Line != 7 || s.SecurityPos.Line != 8 {
		t.Errorf("server %+v", s)
	}
	if len(s.Security) != 1 || s.Security[0].Key != "clientCertificate" || s.Security[0].Type != "X509" || s.Security[0].Pos.Line != 9 {
		t.Errorf("security %+v", s.Security)
	}
	if got := operationKeys(doc.Receives()); !slices.Equal(got, []string{"Register", "Unregister", "Publish", "Ack"}) {
		t.Errorf("receives %v", got)
	}
	if got := operationKeys(doc.Sends()); !slices.Equal(got, []string{"Deliver"}) {
		t.Errorf("sends %v", got)
	}
	ch := doc.Channels[0]
	if ch.Address != "/ws" || ch.AddressPos.Line != 12 || len(ch.Messages) != 10 || ch.ErrorMessage != ch.Messages[9] || ch.ErrorPos.Line != 13 {
		t.Errorf("channel %+v", ch)
	}
	publish := doc.Receives()[2]
	if publish.Channel != ch || publish.Message() != ch.Messages[4] || publish.ReplyMessage().Key != "accepted" || publish.Reply.Channel != ch {
		t.Errorf("Publish %+v", publish)
	}
	if deliver := doc.Sends()[0]; deliver.Message().Key != "delivery" || deliver.Reply != nil || deliver.ReplyMessage() != nil {
		t.Errorf("Deliver %+v", deliver)
	}
	if (&Operation{}).Message() != nil {
		t.Error("an operation without messages has no message")
	}
}
