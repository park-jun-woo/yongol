//ff:func feature=tgmo type=test control=sequence
//ff:what operationKinds — 매개변수는 request에·경로 아닌 것은 query에도, 객체 본문 속성은 request에, 다른 본문은 "body", 꼴이 갈리면 모름
package tgmo

import (
	"maps"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestOperationKinds(t *testing.T) {
	src := `openapi: 3.1.0
info: {title: shop, version: "1"}
paths:
  /posts/{post_id}:
    parameters:
      - {name: post_id, in: path, required: true, schema: {type: integer}}
    put:
      operationId: ReplacePost
      parameters:
        - {name: X-Request-Id, in: header, schema: {type: string}}
        - {name: tag, in: query, schema: {type: [string, "null"]}}
        - {name: note, in: cookie, content: {application/json: {schema: {type: string}}}}
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                title: {type: string}
                userId: {type: integer}
                tag: {type: integer}
      responses:
        "204": {description: replaced}
  /posts:
    get:
      operationId: ListPosts
      parameters:
        - {name: page_size, in: query, schema: {type: integer}}
      responses:
        "200": {description: ok}
    post:
      operationId: CreatePosts
      requestBody:
        content:
          application/json:
            schema: {type: array, items: {type: string}}
      responses:
        "204": {description: created}
  /upload:
    post:
      operationId: Upload
      requestBody:
        content:
          application/x-www-form-urlencoded:
            schema:
              type: object
              properties:
                file_name: {type: string}
                ratio: {type: number}
      responses:
        "204": {description: uploaded}
`
	doc, diags := openapi.Parse("api/openapi.yaml", []byte(src))
	if doc.T == nil {
		t.Fatalf("parse: %v", diags)
	}
	item := doc.T.Paths.Find("/posts/{post_id}")
	got := operationKinds(item, item.Put)
	wantReq := map[string]valueKind{"postid": valueInteger, "xrequestid": valueString, "tag": valueUnknown, "note": valueUnknown, "title": valueString, "userid": valueInteger}
	wantQuery := map[string]valueKind{"xrequestid": valueString, "tag": valueString, "note": valueUnknown}
	if !maps.Equal(got.Request, wantReq) || !maps.Equal(got.Query, wantQuery) {
		t.Fatalf("ReplacePost: %+v", got)
	}
	got = operationKinds(nil, item.Put)
	if _, ok := got.Request["postid"]; ok || got.Request["xrequestid"] != valueString {
		t.Fatalf("nil item: %+v", got)
	}
	posts := doc.T.Paths.Find("/posts")
	got = operationKinds(posts, posts.Get)
	if !maps.Equal(got.Request, map[string]valueKind{"pagesize": valueInteger}) || !maps.Equal(got.Query, map[string]valueKind{"pagesize": valueInteger}) {
		t.Fatalf("ListPosts: %+v", got)
	}
	got = operationKinds(posts, posts.Post)
	if !maps.Equal(got.Request, map[string]valueKind{"body": valueArray}) || got.Query == nil || len(got.Query) != 0 {
		t.Fatalf("CreatePosts: %+v", got)
	}
	upload := doc.T.Paths.Find("/upload")
	got = operationKinds(upload, upload.Post)
	if !maps.Equal(got.Request, map[string]valueKind{"filename": valueString, "ratio": valueNumber}) || len(got.Query) != 0 {
		t.Fatalf("Upload: %+v", got)
	}
}
