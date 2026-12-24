//ff:type feature=generate type=test
//ff:what receiveSpecs — ws 서버 app 둘(chat-room: 답·쓰기·먼저 보내기·업무 없음, tool: 바깥 중개자 선언)의 명세와, 생성 결과와 함께 컴파일할 internal/async·internal/model 대역과 실행 시험
package generate

const receiveAsyncAPI = `asyncapi: 3.1.0
info: {title: t, version: "1"}
servers:
  main: {host: "127.0.0.1:8090", protocol: ws}
channels:
  room:
    address: /ws
    messages:
      join: {payload: {type: object, required: [type], properties: {type: {const: join}, user_id: {type: integer}, email: {type: string}, catalog-of: {type: string}}}}
      joined: {payload: {type: object, required: [type], properties: {type: {const: joined}, user_id: {type: integer}, by: {type: string}, connection: {type: string}, body: {type: object}}}}
      say: {payload: {type: object, required: [type], properties: {type: {const: say}, to: {type: string}, body: {type: object}}}}
      lost: {payload: {type: object, required: [type], properties: {type: {const: lost}}}}
      news: {payload: {type: object, required: [type], properties: {type: {const: news}, body: {type: object}}}}
operations:
  Join:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/join'}]
    reply: {channel: {$ref: '#/channels/room'}, messages: [{$ref: '#/channels/room/messages/joined'}]}
  Say:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/say'}]
  Test:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/lost'}]
  News:
    action: send
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/news'}]
`

const receiveBroker = `asyncapi: 3.1.0
info: {title: t, version: "1"}
servers:
  events: {host: 'broker.example.org:9092', protocol: kafka}
`

const receiveJoin = `# 들어간다

## tangdown:주제
- 이 문서는 ` + "`room` 의 `Join`" + ` 이다

## tangdown:참조
- ` + "`모델` 은 `yongol/model`" + ` 에서 참조한다
- ` + "`응답` 은 `tangstd/response`" + ` 에서 참조한다
- ` + "`error` 는 `tangstd/errors`" + ` 에서 참조한다
- ` + "`expression` 은 `tangstd/expression`" + ` 에서 참조한다

## tangdown:규칙
- ` + "`이메일 있음` 은 {value: 맥락[\"request\"][\"email\"]} 을 기준으로 하는 `expression`.`IsNotEmpty`" + ` 쓰는 규칙이다

## tangdown:사안
- ` + "`이메일 확인`" + ` 의 경우에
  1. ` + "`이메일 있음`" + ` 은 일반 규칙이다

## tangdown:업무
- ` + "`Join`" + ` 을 한다면
  1. {id: 맥락["request"]["user-id"], email: 맥락["request"]["email"]} 로 ` + "`모델`.`UserCreate`" + ` 한다
  2. ` + "`이메일 확인` 이 아니면 {code: 409, message: \"No email\"} 로 `error`.`Response`" + ` 한다
  3. {user-id: 맥락["request"]["user-id"], by: 맥락["current-claim"]["sub"], connection: 맥락["client"]["connection"], body: 맥락["request"]["body"]} 로 ` + "`응답`.`JSON`" + ` 한다
`

const receiveSay = `# 말한다

## tangdown:주제
- 이 문서는 ` + "`room` 의 `Say`" + ` 이다

## tangdown:참조
- ` + "`알림` 은 `yongol/async`" + ` 에서 참조한다

## tangdown:업무
- ` + "`Say`" + ` 를 한다면
  1. {to: 맥락["request"]["to"], payload: {body: 맥락["request"]["body"]}} 로 ` + "`알림`.`News`" + ` 해서 {sent: 맥락["sent"]} 에 쓴다
`

// receiveStubs stand for the packages other generators write: the types of
// internal/async the bridge uses, the send operations of chat-room and a
// model whose rows a rollback drops.
var receiveStubs = map[string]string{
	"internal/async/async.go": `package async

type Call struct {
	Operation              string
	Request       func() map[string]any
	Claim, Client map[string]any
}

type Refusal struct {
	Status        int
	Code, Message string
}

func (r *Refusal) Error() string { return r.Message }
`,
	"internal/async/chatroom/chatroom.go": `package chatroom

import (
	"errors"

	service "github.com/tangine/tangstd/go/pkg/errors"
	"github.com/tangine/tangine/go/pkg/tangine"
)

var Sent []any

var Funcs = tangine.Registry{"News": {Fn: News, Usage: "in: {to: string, payload: map[string]any} out: {sent: bool}"}}

func News(ctx tangine.Context, b tangine.Backing) error {
	to, _ := b.Get(ctx, "to")
	switch to {
	case "broken":
		return errors.New("dial tcp 10.0.0.1: secret")
	case "coded":
		return service.New(0, "not_found", "No such room")
	case "odd":
		return service.New(0, "odd", "secret")
	}
	payload, _ := b.Get(ctx, "payload")
	Sent = append(Sent, payload)
	return b.Set(ctx, "sent", true)
}
`,
	"internal/model/model.go": `package model

import (
	"context"

	"github.com/tangine/tangine/go/pkg/tangine"
)

type txKey struct{}

var Rows []any

func Tx(ctx context.Context, fn func(context.Context) error) error {
	var staged []any
	if err := fn(context.WithValue(ctx, txKey{}, &staged)); err != nil {
		return err
	}
	Rows = append(Rows, staged...)
	return nil
}

func UserCreate(ctx tangine.Context, b tangine.Backing) error {
	id, _ := b.Get(ctx, "id")
	staged := tangine.GoContext(ctx).Value(txKey{}).(*[]any)
	*staged = append(*staged, id)
	return nil
}
`,
	"internal/service/receive_test.go": `package service

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"m/internal/async"
	"m/internal/async/chatroom"
	"m/internal/model"
)

type row struct {
	UserID int64 ` + "`json:\"user_id\"`" + `
	At     time.Time
}

func TestReceive(t *testing.T) {
	ctx, s := context.Background(), &Server{}
	client := map[string]any{"connection": "c1"}
	opaque := map[string]any{"occurredAt": int64(1), "n": int32(2), "row": []row{{UserID: 7}}}
	request := map[string]any{"user-id": int64(1) << 60, "email": "a@b", "body": opaque}
	got, err := s.Receive_chatroom_Join(ctx, async.Call{Request: func() map[string]any { return request }, Claim: map[string]any{"sub": "kim"}, Client: client})
	want := map[string]any{"user-id": int64(1) << 60, "by": "kim", "connection": "c1", "body": map[string]any{
		"occurredAt": int64(1), "n": int64(2), "row": []any{map[string]any{"user-id": int64(7), "at": "0001-01-01T00:00:00Z"}}}}
	if err != nil || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(model.Rows, []any{int64(1) << 60}) {
		t.Fatalf("answer: %#v %v, rows %v", got, err, model.Rows)
	}
	if _, ok := request["catalog"]; ok || len(client) != 1 {
		t.Errorf("the call was changed: %v %v", request, client)
	}

	got, err = s.Receive_chatroom_Join(ctx, async.Call{Request: func() map[string]any { return map[string]any{"user-id": int64(2)} }, Client: client})
	var refused *async.Refusal
	if !errors.As(err, &refused) || *refused != (async.Refusal{Status: 409, Message: "No email"}) || got != nil {
		t.Errorf("refusal: %v %#v", got, err)
	}
	if len(model.Rows) != 1 {
		t.Errorf("a refusal must roll back: %v", model.Rows)
	}

	say := func(to string) error {
		got, err := s.Receive_chatroom_Say(ctx, async.Call{Request: func() map[string]any { return map[string]any{"to": to, "body": opaque} }})
		if got != nil {
			t.Errorf("an operation without a reply answered %v", got)
		}
		return err
	}
	if err := say("c2"); err != nil || len(chatroom.Sent) != 1 {
		t.Errorf("send: %v %v", err, chatroom.Sent)
	}
	refused = nil
	if err := say("coded"); !errors.As(err, &refused) || *refused != (async.Refusal{Status: 404, Code: "not_found", Message: "No such room"}) {
		t.Errorf("service code: %#v", err)
	}
	for _, to := range []string{"broken", "odd"} {
		refused = nil
		if err := say(to); err == nil || errors.As(err, &refused) || !strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: an internal error must stay one: %#v", to, err)
		}
	}
	refused = nil
	if _, err := s.Receive_chatroom_Test(ctx, async.Call{}); !errors.As(err, &refused) || refused.Status != 501 {
		t.Errorf("no document: %#v", err)
	}

	fc := newReceiveContext(ctx, async.Call{})
	if _, ok := fc.Get("current-claim"); ok {
		t.Error("no token, no current-claim")
	}
	if _, err := answer(fc, "X", true); err == nil {
		t.Error("a reply without a response is an error")
	}
}
`,
}
