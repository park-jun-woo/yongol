//ff:func feature=huoa type=test control=sequence
//ff:what Check — 파일이 없으면 없음, nil 문서·모델 없는 문서는 건너뛴다, 받은 app 키 문서 전부에서 경로를 맞추고, 진단은 위치 순·validate·수준은 코드 글자(smoke.hurl 없는 시험은 HUOAV-008도)
package huoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

const checkHurl = `POST {{host}}/posts
{ "title": "a" }
HTTP 201
POST {{host}}/users/7/ban
HTTP 200
GET https://example.com/x
HTTP 200
`

const checkSite = `openapi: 3.1.0
info: {title: t, version: "1"}
paths:
  /posts:
    post:
      operationId: CreatePost
      responses:
        "201": {description: created}
        "409": {description: taken, content: {application/json: {schema: {type: object, required: [code, error], properties: {code: {type: string}, error: {type: string}}}}}}
`

const checkAdmin = `openapi: 3.1.0
info: {title: t, version: "1"}
paths:
  /users/{id}/ban:
    post:
      operationId: BanUser
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
      responses:
        "200": {description: ok}
`

func TestCheck(t *testing.T) {
	if d := Check(nil, nil, false); d != nil {
		t.Fatalf("no files: %v", d)
	}
	files := []hurl.File{parseHurl(t, "tests/scenario-post.hurl", checkHurl)}
	site, admin := parseAPI(t, checkSite), parseAPI(t, checkAdmin)
	d := Check(files, map[string]*openapi.Document{"shop": site, "admin": admin, "nil": nil, "empty": {File: "x.yaml"}}, false)
	if len(d) != 2 || d[0].Code != CodeHUOAL001 || d[0].Level != diagnostic.LevelLint || d[0].Phase != diagnostic.PhaseValidate || d[0].Line != 9 || d[1].Code != CodeHUOAV008 || d[1].Level != diagnostic.LevelCheck || d[1].File != "tests" {
		t.Fatalf("apps: %v", d)
	}
	d = Check(files, map[string]*openapi.Document{"shop": site}, false)
	if len(d) != 3 || d[0].Code != CodeHUOAL001 || d[1].Code != CodeHUOAV008 || d[2].Code != CodeHUOAV001 || d[2].File != "tests/scenario-post.hurl" || d[2].Line != 4 || d[2].Col != 6 {
		t.Fatalf("one app: %v", d)
	}
}
