package oatg

// testAPI is the OpenAPI document the unit tests share. Its operations in
// operations order: ListPosts (open 200 schema), CreatePost (object body,
// 201 with required id and title, 202 without content, 4XX), DeletePost
// (only 200, no content) and ReplacePost (array body, header parameter,
// path-level id, 204 and default).
const testAPI = `openapi: 3.1.0
info: {title: shop, version: "1"}
paths:
  /posts:
    get:
      operationId: ListPosts
      parameters:
        - {name: tag, in: query, schema: {type: string}}
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                additionalProperties: true
    post:
      operationId: CreatePost
      requestBody:
        content:
          application/json:
            schema:
              type: object
              properties:
                title: {type: string}
                body_text: {type: string}
      responses:
        "201":
          description: created
          content:
            application/json:
              schema:
                type: object
                required: [id, title]
                properties:
                  id: {type: integer}
                  title: {type: string}
        "202": {description: queued}
        "4XX":
          description: client error
          content:
            application/json:
              schema: {type: object, properties: {code: {type: string}}}
  /posts/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {type: integer}}
    put:
      operationId: ReplacePost
      parameters:
        - {name: X-Request-Id, in: header, schema: {type: string}}
      requestBody:
        content:
          application/json:
            schema: {type: array, items: {type: string}}
      responses:
        "204": {description: replaced}
        default: {description: error}
    delete:
      operationId: DeletePost
      responses:
        "200": {description: deleted}
`
