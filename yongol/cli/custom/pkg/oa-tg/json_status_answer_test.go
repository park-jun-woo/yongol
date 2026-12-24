//ff:func feature=oatg type=test control=sequence
//ff:what jsonStatusAnswer — 숫자 상태와 body 객체 키, body가 없으면 키 없음, 맥락 body는 키를 모름, 상태가 리터럴이 아니면 거짓
package oatg

import "testing"

func TestJSONStatusAnswer(t *testing.T) {
	bs := testBound(t, "CreatePost",
		"{status: 202, body: {x: 1, y: 2}} 로 `response`.`JSONStatus` 한다",
		"{status: 202} 로 `response`.`JSONStatus` 한다",
		"{status: 409, body: 맥락[\"request\"][\"title\"]} 로 `response`.`JSONStatus` 한다",
		"{status: 맥락[\"request\"][\"title\"]} 로 `response`.`JSONStatus` 한다")
	if a, ok := jsonStatusAnswer(answer{}, bs[0]); !ok || a.Status != 202 || len(a.Keys) != 2 || a.Keys[1].Pos.Line != 11 || a.Opaque {
		t.Errorf("object: %+v", a)
	}
	if a, ok := jsonStatusAnswer(answer{}, bs[1]); !ok || a.Keys != nil || a.Opaque {
		t.Errorf("no body: %+v", a)
	}
	if a, ok := jsonStatusAnswer(answer{}, bs[2]); !ok || a.Status != 409 || !a.Opaque {
		t.Errorf("ctx body: %+v", a)
	}
	if _, ok := jsonStatusAnswer(answer{}, bs[3]); ok {
		t.Error("ctx status")
	}
}
