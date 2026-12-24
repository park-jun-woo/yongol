//ff:func feature=stoa type=test-helper control=sequence
//ff:what fixtureInput — 시험용 프런트 예시를 고정 OpenAPI 문서(fixtureAPI)와 함께 규칙 입력으로 펼친다
package stoa

import (
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// fixtureAPI is the OpenAPI document the detector tests read:
//
//	ListPosts   GET    /posts            query status (required), page
//	GetPost     GET    /posts/{id}       path id (on the path item), header X-Trace
//	CreatePost  POST   /posts            body title*, body*, tags[], info{a}
//	UpdatePost  PATCH  /posts/{id}       body title*, body* (every field required)
//	ReplacePost PUT    /posts/{id}/full  body title, body (none required)
//	DeletePost  DELETE /posts/{id}       204 without body
const fixtureAPI = `openapi: 3.1.0
info: {title: blog, version: "1"}
paths:
  /posts:
    get:
      operationId: ListPosts
      parameters:
        - {name: status, in: query, required: true, schema: {type: string}}
        - {name: page, in: query, schema: {type: integer}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  total: {type: integer}
                  meta: {type: object}
                  posts:
                    type: array
                    items:
                      type: object
                      properties:
                        id: {type: integer}
                        title: {type: string}
                        can_edit: {type: boolean}
                        author: {type: object, properties: {name: {type: string}}}
    post:
      operationId: CreatePost
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [title, body]
              properties:
                title: {type: string}
                body: {type: string}
                tags: {type: array, items: {type: string}}
                info: {type: object, properties: {a: {type: string}}}
      responses:
        "201":
          description: created
          content:
            application/json:
              schema: {type: object, properties: {id: {type: integer}}}
  /posts/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: integer}}
    get:
      operationId: GetPost
      parameters:
        - {name: X-Trace, in: header, required: true, schema: {type: string}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {type: object, properties: {id: {type: integer}, title: {type: string}}}
    patch:
      operationId: UpdatePost
      requestBody:
        content:
          application/json:
            schema: {type: object, required: [title, body], properties: {title: {type: string}, body: {type: string}}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {type: object, properties: {id: {type: integer}}}
    delete:
      operationId: DeletePost
      responses:
        "204": {description: gone}
  /posts/{id}/full:
    parameters:
      - {name: id, in: path, required: true, schema: {type: integer}}
    put:
      operationId: ReplacePost
      requestBody:
        content:
          application/json:
            schema: {type: object, properties: {title: {type: string}, body: {type: string}}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema: {type: object, properties: {id: {type: integer}}}
`

// fixtureInput reads a frontend example (page.html first, see exampleDir)
// of the app blog with fixtureAPI into the rule input.
func fixtureInput(t *testing.T, frontend string) *input {
	t.Helper()
	site, _ := parseSite(t, frontend)
	return newInput(map[string]*stml.Site{"blog": site}, map[string]*openapi.Document{"blog": parseAPI(t, fixtureAPI)})
}
