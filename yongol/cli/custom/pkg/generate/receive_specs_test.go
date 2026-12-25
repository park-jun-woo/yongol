//ff:type feature=generate type=test
//ff:what receiveSpecs — ws 서버 app 둘(chat-room: 답·쓰기·먼저 보내기·업무 없음, tool: 바깥 중개자 선언)의 명세와, 생성 결과와 함께 컴파일할 send 업무·internal/model 대역과 실행 시험(답의 원문은 생성한 internal/async가 만든 프레임으로 본다)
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

// receiveStubs stand for the packages other generators write: the send
// operations of chat-room and a model whose rows a rollback drops.
var receiveStubs = map[string]string{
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
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tangine/tangine/go/pkg/tangine"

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

// label and tags write their JSON themselves, tags by a method of its pointer.
type label map[string]any

func (label) MarshalJSON() ([]byte, error) { return []byte("\"label\""), nil }

type tags []any

func (*tags) MarshalJSON() ([]byte, error) { return []byte("\"tags\""), nil }

// loop, and ping with pong, are types made of themselves alone.
type loop []loop

type ping []*pong

type pong [1]ping

// The answer of a flow goes through the bridge and internal/async: what is
// written in a json.RawMessage or json.Number is in the frame as it was,
// whatever Go maps, slices and arrays are around it.
func TestReceiveText(t *testing.T) {
	quoted := func(s string) string { return strings.ReplaceAll(s, "'", "\"") }
	text := quoted("{'unit_price':1.23400,'big':9007199254740993,'userName':'\\u0041<','sent-at':[1.0,{'b':0.10,'a':1E+2}]}")
	raw := json.RawMessage(text)
	var body any
	contract := async.NewContract([]*async.Channel{{Address: "/ws", Operations: []*async.Operation{{
		Name:      "Join",
		Message:   async.NewMessage("join", "", "{}", quoted("{'type':'object'}")),
		Signature: "{}",
		Reply: async.NewMessage("joined", "", quoted("{'type':'joined'}"), quoted("{'type':'object','properties':{'type':{'const':'joined'},'user_id':{'type':'integer'},"+
			"'body':{'type':'object','properties':{'deliveries':{'type':'array','items':{'type':'object','required':['sent_at'],'properties':{'sent_at':{'type':'integer'},'payload':{'type':'object','properties':{'unit_price':{'type':'number'}}}}}}}}}}")),
	}}}}, nil)
	contract.Init(map[string]async.Handler{"Join": func(ctx context.Context, call async.Call) (map[string]any, error) {
		return (&Server{}).Receive_chatroom_Join(ctx, async.Call{
			Request: func() map[string]any { return map[string]any{"user-id": int64(3), "email": "a@b", "body": body} },
			Claim:   map[string]any{"sub": "kim"},
			Client:  map[string]any{"connection": "c1"},
		})
	}})
	frames := tangine.NewContext()
	if err := contract.Frames(frames, tangine.Backing{
		tangine.InSpec{Name: "address", Value: "/ws"},
		tangine.OutSpec{Name: "receive", Path: []string{"receive"}},
		tangine.OutSpec{Name: "send", Path: []string{"send"}},
	}); err != nil {
		t.Fatal(err)
	}
	v, _ := frames.Get("receive")
	receive := v.(func(context.Context, []byte) ([]byte, error))

	free := func(v any) map[string]any { return map[string]any{"free": v} }
	for name, c := range map[string]struct {
		body any
		want string
	}{
		"[]map[string]any": {map[string]any{"deliveries": []map[string]any{{"sent-at": int64(9007199254740993), "payload": raw}}}, "{'deliveries':[{'payload':" + text + ",'sent_at':9007199254740993}]}"},
		"[]any":            {map[string]any{"deliveries": []any{map[string]any{"sent-at": 1, "payload": raw}}}, "{'deliveries':[{'payload':" + text + ",'sent_at':1}]}"},
		"typed maps":       {map[string]map[string]json.RawMessage{"free": {"a_B": raw}}, "{'free':{'a_B':" + text + "}}"},
		"arrays":           {free([1][1]json.RawMessage{{raw}}), "{'free':[[" + text + "]]}"},
		"pointers":         {free(&[]*json.RawMessage{&raw, nil}), "{'free':[" + text + ",null]}"},
		"json.Number":      {free([]any{[]json.Number{"1.23400", "9007199254740993123"}, map[string]json.Number{"a_B": "1E+2"}}), "{'free':[[1.23400,9007199254740993123],{'a_B':1E+2}]}"},
		"null":             {free([]map[string]any{nil, {"m": map[string]any(nil), "l": []any(nil), "r": json.RawMessage(nil), "n": nil}}), "{'free':[null,{'l':null,'m':null,'n':null,'r':null}]}"},
		"nil map and list": {free(map[string]any{"m": map[string]any(nil), "l": []any(nil), "n": nil}), "{'free':{'l':[],'m':{},'n':null}}"},
		"struct":           {free([]map[string]any{{"row": []row{{UserID: 7}}, "raw": raw}}), "{'free':[{'raw':" + text + ",'row':[{'At':'0001-01-01T00:00:00Z','user_id':7}]}]}"},
		"typed, then any":  {free([]map[string]any{{"l": []any{row{UserID: 7}, map[string]any{"p": &row{UserID: 8}}}}}), "{'free':[{'l':[{'At':'0001-01-01T00:00:00Z','user_id':7},{'p':{'At':'0001-01-01T00:00:00Z','user_id':8}}]}]}"},
		"struct in []any":  {free([]any{row{UserID: 7}, map[string]any{"p": &row{UserID: 8}, "raw": raw}, []*row{{UserID: 9}}}), "{'free':[{'at':'0001-01-01T00:00:00Z','user-id':7},{'p':{'at':'0001-01-01T00:00:00Z','user-id':8},'raw':" + text + "},[{'at':'0001-01-01T00:00:00Z','user-id':9}]]}"},
		"any, then typed":  {free([]any{[]map[string]any{{"p": row{UserID: 7}}}, row{UserID: 8}}), "{'free':[[{'p':{'At':'0001-01-01T00:00:00Z','user_id':7}}],{'at':'0001-01-01T00:00:00Z','user-id':8}]}"},
		"recursive types":  {free([]any{loop{{}, nil}, ping{{nil}, nil}, []map[string]any{{"l": loop{{}}}}}), "{'free':[[[],null],[[null],null],[{'l':[[]]}]]}"},
		"map of structs":   {free(map[string]row{"a_B": {UserID: 7}}), "{'free':{'a_B':{'At':'0001-01-01T00:00:00Z','user_id':7}}}"},
		"[]byte":           {free([]map[string]any{{"one": []byte("hi"), "more": [][]byte{[]byte("hi"), nil}}}), "{'free':[{'more':['aGk=',null],'one':'aGk='}]}"},
		"marshalers":       {free([]map[string]any{{"l": label{"raw": raw}, "ls": []label{{}}, "ts": []tags{{raw}}, "at": time.Time{}}}), "{'free':[{'at':'0001-01-01T00:00:00Z','l':'label','ls':['label'],'ts':['tags']}]}"},
		"other values":     {free([]map[string]any{{"n": int32(2), "big": int64(9007199254740993), "f": 1.5, "b": true, "list": []string{"x"}}}), "{'free':[{'b':true,'big':9007199254740993,'f':1.5,'list':['x'],'n':2}]}"},
	} {
		body = c.body
		got, err := receive(context.Background(), []byte("{}"))
		if want := quoted("{'body':" + c.want + ",'by':'kim','connection':'c1','type':'joined','user_id':3}"); err != nil || string(got) != want {
			t.Errorf("%s:\n got %s %v\nwant %s", name, got, err, want)
		}
	}
	if string(raw) != text {
		t.Errorf("the text was changed: %s", raw)
	}

	itself := []map[string]any{{}}
	itself[0]["free"] = itself
	if _, err := messageValue(itself); err == nil || !strings.Contains(err.Error(), "nested too deeply") {
		t.Errorf("a map in itself: %v", err)
	}
}
`,
}
