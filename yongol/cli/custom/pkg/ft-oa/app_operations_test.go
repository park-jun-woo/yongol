//ff:func feature=ftoa type=test control=sequence
//ff:what appOperations — 경로 순, 그 안에서 메서드 순으로 펼치고 app·operationId·익명 여부를 단다
package ftoa

import "testing"

func TestAppOperations(t *testing.T) {
	doc := parseAPI(t, `openapi: 3.1.0
info: {title: t, version: "1"}
security:
  - bearerAuth: []
paths:
  /b:
    post:
      operationId: PostB
      responses:
        "200": {description: ok}
    get:
      operationId: GetB
      security: []
      responses:
        "200": {description: ok}
  /a:
    get:
      responses:
        "200": {description: ok}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
`)
	got := appOperations("shop", doc)
	if len(got) != 3 || got[0].Route != "/a" || got[0].ID != "" || got[1].Method != "GET" || got[1].ID != "GetB" || !got[1].Anonymous || got[2].ID != "PostB" || got[2].Anonymous || got[2].App != "shop" || got[2].Op == nil {
		t.Fatalf("%+v", got)
	}
}
