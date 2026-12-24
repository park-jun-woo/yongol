package huoa

// testAPI is the OpenAPI document most unit tests match requests against:
// a list with an object response, a create with a required body and a
// range response, a parameter route with 5xx, and a static route beside
// it with only default. Every error response is the shared Error
// response, whose body holds code and error (OAV-006, OAV-007).
const testAPI = `openapi: 3.1.0
info: {title: t, version: "1"}
paths:
  /posts:
    get:
      operationId: ListPosts
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                type: object
                properties:
                  items:
                    type: array
                    items:
                      type: object
                      properties:
                        id: {type: integer}
                  meta: {type: object}
    post:
      operationId: CreatePost
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [title]
              properties:
                title: {type: string}
      responses:
        "201": {description: created}
        "4XX": {$ref: '#/components/responses/Error'}
  /posts/{id}:
    get:
      operationId: GetPost
      parameters:
        - {name: id, in: path, required: true, schema: {type: integer}}
      responses:
        "200": {description: ok}
        "404": {$ref: '#/components/responses/Error'}
        "500": {$ref: '#/components/responses/Error'}
  /posts/latest:
    get:
      operationId: LatestPost
      responses:
        default: {$ref: '#/components/responses/Error'}
components:
  responses:
    Error:
      description: error
      content:
        application/json:
          schema:
            type: object
            required: [code, error]
            properties:
              code: {type: string}
              error: {type: string}
`
