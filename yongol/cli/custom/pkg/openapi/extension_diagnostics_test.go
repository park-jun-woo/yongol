//ff:func feature=openapi type=test control=sequence
//ff:what extensionDiagnostics — 어디에 있든 모르는·자리 틀린 x-yongol*을 키 위치로, 다른 x-*와 속성 이름은 두고
package openapi

import (
	"reflect"
	"testing"
)

func TestExtensionDiagnostics(t *testing.T) {
	src := `openapi: 3.1.0
info:
  title: t
  version: "1"
  x-yongol-bad: 1
paths:
  /a:
    x-yongol-path: 1
    get:
      operationId: A
      x-yongol-token-type: mfa_pending
      responses:
        "200":
          description: ok
          x-yongol-resp: 1
          content:
            application/json:
              schema:
                type: object
                x-yongol-token-type: nope
                x-other: fine
                properties:
                  x-yongol-prop: {type: string}
                  self: {$ref: '#/components/schemas/Node'}
components:
  schemas:
    Node:
      type: object
      x-yongol-node: 1
      properties:
        next: {$ref: '#/components/schemas/Node'}
`
	doc, _ := Parse("f.yaml", []byte(src))
	got := orderDiagnostics(extensionDiagnostics("f.yaml", doc.T))
	want := []string{"5:3 OAV-002", "8:5 OAV-002", "15:11 OAV-002", "20:17 OAV-002", "29:7 OAV-002"}
	if !reflect.DeepEqual(diagLines(got), want) {
		t.Errorf("got %v", got)
	}
}
