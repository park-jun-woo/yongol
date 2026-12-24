//ff:func feature=generate type=test control=sequence
//ff:what opResponses 시험 — JSON·내용 없음 응답을 op별 상태 순으로, 다른 타입은 무시
package generate

import (
	"reflect"
	"testing"
)

func TestOpResponses(t *testing.T) {
	ops := []string{"GetMe", "GetV2User", "Bare"}
	types := []string{"GetMe401JSONResponse", "GetMe200JSONResponse", "GetMeRequestObject", "GetMe204Response", "GetV2User200JSONResponse", "Other200JSONResponse", "GetMe200TextResponse", "GetMedefaultJSONResponse"}
	want := []apiOp{
		{Name: "GetMe", Responses: []apiResponse{{200, "GetMe200JSONResponse", true}, {204, "GetMe204Response", false}, {401, "GetMe401JSONResponse", true}}},
		{Name: "GetV2User", Responses: []apiResponse{{200, "GetV2User200JSONResponse", true}}},
		{Name: "Bare"},
	}
	if got := opResponses(ops, types); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
