//ff:func feature=external type=generator control=sequence
//ff:what buildOperation — operation 하나를 do로: operationId → Go 이름·파일, 매개변수·본문·보안 입력, 출력 타입. 만들 수 없으면 까닭
package external

import (
	"errors"
	"fmt"
	"go/token"

	"github.com/getkin/kin-openapi/openapi3"
)

// buildOperation makes the do of the operation op (method, path; item is
// its path item, for the shared parameters). The function name is the
// operationId in PascalCase. Inputs in Usage order: path, query, header
// and cookie parameters, the JSON body, the credentials; base-url-env is
// added by usage. It is an error, naming why, when the operation has no
// operationId, the name is no exported Go identifier, an input has no
// kebab-case name, two inputs share a name, or a required body is not
// JSON.
func buildOperation(doc *openapi3.T, item *openapi3.PathItem, op *openapi3.Operation, method, path string) (operation, error) {
	if op.OperationID == "" {
		return operation{}, errors.New("no operationId")
	}
	name := pascalName(op.OperationID)
	if !token.IsIdentifier(name) || !token.IsExported(name) {
		return operation{}, fmt.Errorf("operationId %q gives no exported Go name", op.OperationID)
	}
	params, err := parameters(item, op)
	if err != nil {
		return operation{}, err
	}
	body, err := bodyParams(op, params)
	if err != nil {
		return operation{}, err
	}
	creds, err := securityParams(doc, op)
	if err != nil {
		return operation{}, err
	}
	params = append(append(params, body...), creds...)
	if err := checkInputs(params); err != nil {
		return operation{}, err
	}
	o := operation{
		Name: name, File: fileName(name), ID: op.OperationID, Method: method, Path: path,
		Summary: oneLine(op.Summary), Params: params, Out: resultType(op),
	}
	o.Usage = usage(o)
	return o, nil
}
