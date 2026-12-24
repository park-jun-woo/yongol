package huoa

// testSecureAPI is the OpenAPI document of the credential tests: global
// bearer security, a public sign-in (security: []), a protected profile
// read and a protected post create.
const testSecureAPI = `openapi: 3.1.0
info: {title: shop, version: "1"}
security:
  - bearerAuth: []
paths:
  /login:
    post:
      operationId: Login
      security: []
      responses:
        "200": {description: ok}
  /me:
    get:
      operationId: GetMe
      responses:
        "200": {description: ok}
  /posts:
    post:
      operationId: CreatePost
      security:
        - bearerAuth: []
      responses:
        "201": {description: created}
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
`
