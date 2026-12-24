//ff:func feature=generate type=test control=sequence
//ff:what bridgeFor 시험 — 가장 작은 2xx가 성공, 본문 있는 4xx·5xx가 오류, 3xx·본문 없는 오류는 뺀다
package generate

import (
	"reflect"
	"testing"
)

func TestBridgeFor(t *testing.T) {
	op := apiOp{Name: "Login", Responses: []apiResponse{
		{200, "Login200JSONResponse", true}, {201, "Login201JSONResponse", true}, {302, "Login302Response", false},
		{401, "Login401JSONResponse", true}, {404, "Login404Response", false}, {500, "Login500JSONResponse", true},
	}}
	flow := &flowRef{Import: "m/internal/tangdown/auth/Login", Alias: "flowLogin", Func: "Login"}
	got := bridgeFor("m", "shop", op, flow)
	want := bridgeData{Module: "m", API: "m/internal/api/shop", Name: "Login", Flow: flow, Success: &op.Responses[0], Errors: []apiResponse{op.Responses[3], op.Responses[5]}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	if b := bridgeFor("m", "shop", apiOp{Name: "X"}, nil); b.Success != nil || b.Errors != nil || b.Flow != nil {
		t.Errorf("no responses: %+v", b)
	}
}
