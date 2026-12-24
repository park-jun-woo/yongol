//ff:func feature=ftoa type=test control=sequence
//ff:what Check — features가 nil이면 없음, nil 문서·모델 없는 문서는 건너뛴다, 받은 app 키 문서 전부에서 op를 찾고, 진단은 위치 순·validate·check
package ftoa

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

const checkFeatures = `features:
  - id: post
    name: 판매글
    desc: 판매글
    ops:
      - op: CreatePost
        path: POST /posts
        desc: 올린다
        public: true
      - op: BanUser
        path: POST /admin/users/{id}/ban
        desc: 막는다
        public: true
`

const checkSite = `openapi: 3.1.0
info: {title: t, version: "1"}
paths:
  /posts:
    post:
      operationId: CreatePost
      responses:
        "201": {description: created}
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
    get:
      parameters:
        - {name: id, in: path, required: true, schema: {type: string}}
      responses:
        "200": {description: ok}
`

func TestCheck(t *testing.T) {
	f := parseFeatures(t, checkFeatures)
	if d := Check(nil, nil); d != nil {
		t.Fatalf("nil features: %v", d)
	}
	site := parseAPI(t, checkSite)
	admin := parseAPI(t, checkAdmin)
	d := Check(f, map[string]*openapi.Document{"shop": site, "admin": admin, "nil": nil, "empty": {File: "x.yaml"}})
	if len(d) != 1 || d[0].Code != CodeFTOAV002 || d[0].Level != diagnostic.LevelCheck || d[0].Phase != diagnostic.PhaseValidate || d[0].File != "api/openapi.yaml" || d[0].Line != 11 {
		t.Fatalf("apps: %v", d)
	}
	d = Check(f, map[string]*openapi.Document{"admin": admin, "shop": site})
	d2 := Check(f, map[string]*openapi.Document{"shop": site})
	if len(d) != 1 || len(d2) != 1 || d2[0].Code != CodeFTOAV001 || d2[0].File != "features.yaml" || d2[0].Line != 10 {
		t.Fatalf("one app: %v / %v", d, d2)
	}
}
