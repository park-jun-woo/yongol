package openapi

// validDoc is a small OpenAPI 3.1.0 document kin-openapi accepts: one path
// with a parameter, a request body and a $ref'd response schema.
const validDoc = `openapi: 3.1.0
info:
  title: t
  version: "1"
paths:
  /users/{id}:
    get:
      operationId: GetUser
      x-yongol-token-type: mfa_pending
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: integer
      responses:
        "200":
          description: ok
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/User'
components:
  schemas:
    User:
      type: object
      required: [name]
      properties:
        name:
          type: string
          maxLength: 20
`
