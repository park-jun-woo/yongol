package generate

// securedOpenAPI has a document-wide bearer requirement, one operation that
// opts out (security: []) and one that inherits it.
const securedOpenAPI = `openapi: 3.1.0
info: {title: t, version: "1"}
security: [{bearerAuth: []}]
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer}
paths:
  /login:
    post:
      operationId: Login
      security: []
      responses:
        "204": {description: ok}
  /me:
    get:
      operationId: GetMe
      responses:
        "204": {description: ok}
  /health:
    get:
      operationId: Health
      security: []
      responses:
        "204": {description: ok}
`
