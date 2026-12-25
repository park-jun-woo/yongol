//ff:type feature=generate type=test
//ff:what mobileOpenAPI — 모바일 시험의 HTTP 계약: 공개 조회, 경로·쿼리 값과 JSON 본문이 있는 bearer 오퍼레이션, 바이너리 답, default 답
package generate

const mobileOpenAPI = `openapi: 3.1.0
info: {title: phone, version: "1"}
security: [{bearerAuth: []}]
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
paths:
  /status:
    get:
      operationId: ReadStatus
      security: []
      responses:
        "200": {description: ok, content: {application/json: {schema: {type: object, properties: {up: {type: boolean}}}}}}
  /notes/{note_id}:
    put:
      operationId: SaveNote
      parameters:
        - {name: note_id, in: path, required: true, schema: {type: integer}}
        - {name: draft_only, in: query, schema: {type: boolean}}
      requestBody: {required: true, content: {application/json: {schema: {type: object, required: [text], properties: {text: {type: string}}}}}}
      responses:
        "204": {description: saved}
        default: {description: refused, content: {application/json: {schema: {type: object, required: [code, error], properties: {code: {type: string}, error: {type: string}}}}}}
  /photo:
    get:
      operationId: ReadPhoto
      responses:
        "200": {description: ok, content: {application/octet-stream: {schema: {type: string, format: binary}}}}
`
