//ff:func feature=asyncapi type=test-helper control=sequence
//ff:what checkClientDoc — TestParseClient의 문서가 담은 모델: 생략한 messages는 채널의 모든 메시지, []는 없음
package asyncapi

import "testing"

func checkClientDoc(t *testing.T, d *Document) {
	t.Helper()
	if d.IsServer() || d.Role != RoleClient || d.Servers[0].Protocol != "kafka" || len(d.Channels) != 1 || len(d.Operations) != 3 {
		t.Fatalf("document %+v", d)
	}
	ch, take, put, none := d.Channels[0], d.Operations[0], d.Operations[1], d.Operations[2]
	if ch.Key != "q~1x/y" || ch.Address != "" || ch.AddressPos.Line != 8 || len(ch.Messages) != 2 || ch.Messages[0].Payload != nil || ch.Frames != nil {
		t.Errorf("channel %+v", ch)
	}
	if take.Channel != ch || len(take.Messages) != 2 || take.Reply.Channel != ch || take.Reply.Messages != nil {
		t.Errorf("take %+v", take)
	}
	if put.Action != "send" || put.Channel != nil || none.Channel != ch || len(none.Messages) != 0 || none.Reply == nil || none.Reply.Channel != nil {
		t.Errorf("put %+v, none %+v", put, none)
	}
}
