//ff:func feature=generate type=test control=sequence
//ff:what TestMobileData — 계약에서 플랫폼 생성기로 넘기는 값이 정확한지 확인한다: route_prefix를 붙인 경로, 인증, 파라미터·본문·응답 형식, 모바일 관점으로 뒤집은 메시지 방향과 회신, 플랫폼별 사용자 소스 목록
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestMobileData(t *testing.T) {
	fs := mobileSpecs(t, "android, ios", mobileCustomFiles)
	out, err := mobileOutputs(fs, manifest.Resolve(fs.Manifest.Manifest))
	if err != nil || len(out) != 2 || out[0].Target != "android" || out[1].Target != "ios" {
		t.Fatalf("outputs: %+v %v", out, err)
	}
	want := mobileData{
		Name: "phone", ApplicationID: "com.example.phone", Origin: "https://gateway.example", Version: "0.1.0",
		HTTP: []mobileHTTP{
			{ID: "SaveNote", Method: "PUT", Path: "/phone/notes/{note_id}", Request: "application/json", Required: true, Bearer: true,
				Params:    []mobileParam{{Name: "note_id", In: "path", Type: "integer", Required: true}, {Name: "draft_only", In: "query", Type: "boolean"}},
				Responses: []mobileResponse{{Status: "204"}, {Status: "default", Type: "application/json"}}},
			{ID: "ReadPhoto", Method: "GET", Path: "/phone/photo", Responses: []mobileResponse{{Status: "200", Type: "application/octet-stream"}}, Bearer: true},
			{ID: "ReadStatus", Method: "GET", Path: "/phone/status", Responses: []mobileResponse{{Status: "200", Type: "application/json"}}},
		},
		WS: []mobileWS{
			{ID: "AskRoom", Path: "/phone/live", Action: "send", Message: "askRoom", Reply: "roomAnswer", Auth: "bearer"},
			{ID: "LeaveRoom", Path: "/phone/live", Action: "send", Message: "leaveRoom", Auth: "bearer"},
			{ID: "RoomNews", Path: "/phone/live", Action: "receive", Message: "roomNews", Auth: "bearer"},
		},
		Custom: []string{"Extra.kt", "ui/home/Home.kt"},
	}
	if !reflect.DeepEqual(out[0].Data, want) {
		t.Errorf("android:\n%+v\nwant\n%+v", out[0].Data, want)
	}
	want.Custom = []string{"Extra.swift", "ui/home/Home.swift"}
	if !reflect.DeepEqual(out[1].Data, want) {
		t.Errorf("ios:\n%+v\nwant\n%+v", out[1].Data, want)
	}
}
