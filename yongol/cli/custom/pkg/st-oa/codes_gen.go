// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package stoa

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeSTOAV010 = "STOAV-010" // data-fetch, data-action or data-logout names an operationId that the OpenAPI document of its app does not have
	CodeSTOAV011 = "STOAV-011" // data-fetch names an OpenAPI operation that is not GET
	CodeSTOAV012 = "STOAV-012" // data-action or data-logout names a GET OpenAPI operation
	CodeSTOAV013 = "STOAV-013" // data-in of a fetch or action names no argument of its OpenAPI operation (a path or query parameter, or a top-level request body field of an action)
	CodeSTOAV014 = "STOAV-014" // fetch or action does not fill a path parameter or required query parameter of its OpenAPI operation in data-in
	CodeSTOAV015 = "STOAV-015" // data-action does not send a required request body field of its OpenAPI operation
	CodeSTOAV016 = "STOAV-016" // bare data-in of an action sends an event field that the request body of its OpenAPI operation does not have
	CodeSTOAV017 = "STOAV-017" // data-out of a fetch or action names a result that the 2xx response body of its OpenAPI operation does not have
	CodeSTOAV018 = "STOAV-018" // value type of a data-in entry of a fetch or action does not fit the type of the OpenAPI parameter or request body field it fills
	CodeSTOAV019 = "STOAV-019" // value type of a data-in entry of a component does not fit the prop type of its contract
	CodeSTOAV020 = "STOAV-020" // component contract $ref names no schema under components.schemas of the OpenAPI document of its app
	CodeSTOAV021 = "STOAV-021" // data-action calls a non-GET OpenAPI operation and names no data-redirect page
)
