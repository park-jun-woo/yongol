//ff:type feature=oapg type=model
//ff:what operation — OpenAPI operation 하나(app 문서, operationId, 원본 operation)
package oapg

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// operation is one operation of one app's OpenAPI document.
type operation struct {
	Doc *openapi.Document
	ID  string
	Op  *openapi3.Operation
}
