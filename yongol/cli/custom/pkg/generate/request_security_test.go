//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGeneratedRequestSecurity — 생성한 백엔드의 입력 제약과 경로 우선순위, HTML 정책(testdata/html_policy_test.go.txt)을 확인한다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedRequestSecurity(t *testing.T) {
	if testing.Short() {
		t.Skip("generated integration")
	}
	for _, bin := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin)
		}
	}
	fs, dir := backendFullstack(t)
	spec := strings.Replace(officeOpenAPI, "components:\n", `components:
  schemas:
    Html: {type: string, contentMediaType: text/html}
    Post:
      type: object
      required: [html]
      properties:
        html: {type: string, contentMediaType: text/html}
  requestBodies:
    PostBody:
      required: true
      content:
        application/json:
          schema:
            type: object
            required: [html]
            properties:
              html: {type: string, contentMediaType: text/html}
`, 1) + `
  /items/{id}:
    post:
      operationId: PutItem
      parameters:
        - {in: path, name: id, required: true, schema: {type: integer, minimum: 1}}
        - {in: query, name: code, required: true, schema: {type: string, pattern: "^[a-z]+$"}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [name]
              properties:
                name: {type: string, minLength: 2, maxLength: 4}
      responses:
        "204": {description: ok}
  /posts/{slug}:
    parameters:
      - {in: path, name: slug, required: true, schema: {type: string}}
    post:
      operationId: SavePost
      parameters:
        - {in: query, name: html, schema: {type: string}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [title, html]
              properties:
                title: {type: string}
                html: {type: string, contentMediaType: text/html, minLength: 3}
                text: {type: string, format: text, contentMediaType: text/plain}
                number: {type: integer, format: int64}
                rate: {type: number}
                lines: {type: array, items: {type: string, contentMediaType: text/html}}
                meta: {type: object, properties: {html: {type: string, contentMediaType: text/html}}}
      responses:
        "204": {description: ok}
    put:
      operationId: ReplacePost
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [html]
              properties:
                html: {type: string}
      responses:
        "204": {description: ok}
  /ref-property:
    post:
      operationId: SaveRefProperty
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [html]
              properties:
                html: {$ref: "#/components/schemas/Html"}
      responses:
        "204": {description: ok}
  /ref-schema:
    post:
      operationId: SaveRefSchema
      requestBody:
        required: true
        content:
          application/json:
            schema: {$ref: "#/components/schemas/Post"}
      responses:
        "204": {description: ok}
  /ref-body:
    post:
      operationId: SaveRefBody
      requestBody: {$ref: "#/components/requestBodies/PostBody"}
      responses:
        "204": {description: ok}
  /all-of:
    post:
      operationId: SaveAllOf
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [html]
              properties:
                html: {type: string, contentMediaType: text/html}
              allOf:
                - type: object
                  required: [title]
                  properties:
                    title: {type: string}
      responses:
        "204": {description: ok}
  /vendor-json:
    post:
      operationId: SaveVendor
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [html]
              properties:
                html: {type: string, contentMediaType: text/html}
          application/vnd.api+json:
            schema:
              type: object
              required: [html]
              properties:
                html: {type: string, contentMediaType: text/html}
      responses:
        "204": {description: ok}
  /files:
    post:
      operationId: SaveFile
      requestBody:
        required: true
        content:
          application/octet-stream:
            schema: {type: string, format: binary}
      responses:
        "204": {description: ok}
`
	doc := fs.Apps["back-office"].OpenAPI
	doc.T = loadOpenAPI(t, spec)
	if err := os.WriteFile(doc.File, []byte(spec), 0600); err != nil {
		t.Fatal(err)
	}
	if err := generateBackend(fs, dir); err != nil {
		t.Fatal(err)
	}
	for file, src := range map[string]string{
		"cmd/validation_test.go": `package main
import ("testing"; "strings"; "net/http/httptest"; "github.com/gin-gonic/gin"; api "example.com/be/internal/api/backoffice")
func TestSchema(t *testing.T){
 r:=gin.New()
 r.POST("/admin/items/:id",validateRequest(api.GetSwagger,"/admin"),func(c *gin.Context){
 var body map[string]string
 if c.ShouldBindJSON(&body)!=nil || body["name"]!="good"{t.Error("body not preserved")}
 c.Status(204)
 })
 for _,tc:=range []struct{path,name string;status int}{
 {"1?code=ok","good",204},{"0?code=ok","good",400},{"1?code=3","good",400},{"1?code=ok","a",400},{"1?code=ok","longer",400},
 }{
 w:=httptest.NewRecorder()
 req:=httptest.NewRequest("POST","/admin/items/"+tc.path,strings.NewReader("{\"name\":\""+tc.name+"\"}"))
 req.Header.Set("Content-Type","application/json")
 r.ServeHTTP(w,req)
 if w.Code!=tc.status{t.Errorf("%+v: %d",tc,w.Code)}
 }
}`,
		"internal/service/priority_test.go": `package service
import "testing"
func TestPathPriority(t *testing.T){
 req,q,err:=requestMaps(map[string]any{"UserID":1,"Params":map[string]any{"user_id":2,"page":4},"Body":map[string]any{"user-id":3,"page":5}})
 if err!=nil||req["user-id"]!=int64(1)||q["user-id"]!=int64(2)||req["page"]!=int64(4){t.Fatal(req,q,err)}
}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	placeFile(t, "html_policy_test.go.txt", filepath.Join(dir, "cmd", "html_policy_test.go"))
	cmd := exec.Command("go", "test", "-mod=mod", "./cmd", "./internal/service")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
