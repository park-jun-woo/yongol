//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what answerOf — JSON은 성공 상태와 인자 키, JSONStatus는 숫자 상태, NoContent는 204, 그 밖의 do는 거짓
package oatg

import "testing"

func TestAnswerOf(t *testing.T) {
	bs := testBound(t, "CreatePost",
		"{title: \"a\", id: 1} 로 `response`.`JSON` 한다",
		"{status: 202, body: {x: 1}} 로 `response`.`JSONStatus` 한다",
		"{status: 맥락[\"request\"][\"title\"]} 로 `response`.`JSONStatus` 한다",
		"`response`.`NoContent` 한다",
		"{name: \"a\", value: \"b\"} 로 `response`.`Header` 한다",
		"{title: \"a\"} 로 `모델`.`PostCreate` 한다")
	var got []answer
	for _, b := range bs {
		if a, ok := answerOf(b); ok {
			got = append(got, a)
		}
	}
	if len(got) != 3 {
		t.Fatalf("%+v", got)
	}
	if got[0].Func != "JSON" || got[0].Status != 201 || len(got[0].Keys) != 2 || got[0].Keys[1].Name != "id" || got[0].Pos.Line != 11 {
		t.Errorf("json: %+v", got[0])
	}
	if got[1].Func != "JSONStatus" || got[1].Status != 202 || len(got[1].Keys) != 1 {
		t.Errorf("status: %+v", got[1])
	}
	if got[2].Func != "NoContent" || got[2].Status != 204 || got[2].Keys != nil || got[2].Pos.Line != 14 || got[2].Pos.Col != 6 {
		t.Errorf("no content: %+v", got[2])
	}
}
