// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package openapi

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead               = "OAP-001"   // OpenAPI file of an app (yongol/<app>/api/openapi.yaml) exists but cannot be read (it is a folder or its permissions forbid it)
	CodeSyntax             = "OAP-002"   // OpenAPI document has a YAML/JSON syntax error, a duplicate key, or a value of the wrong type
	CodeRef                = "OAP-003"   // OpenAPI $ref cannot be resolved (missing target or file, remote URL, or an object of the wrong kind)
	CodeLoad               = "OAP-004"   // OpenAPI document fails to load in kin-openapi for a reason other than YAML syntax or a $ref
	CodeVersion            = "OAP-005"   // OpenAPI document declares an openapi version other than 3.1.0, or none
	CodeSpec               = "OAV-001"   // OpenAPI document element breaks the OpenAPI 3.1 specification (kin-openapi T.Validate error)
	CodeUnknownExtension   = "OAV-002"   // OpenAPI document has an unknown x-yongol* extension key, one on an element it does not belong to, or an x-yongol-observe that is not a list of static routes outside paths
	CodePathParamRepeat    = "OAV-003"   // OpenAPI path names one {parameter} twice (/a/{id}/b/{id})
	CodePathParamConflict  = "OAV-004"   // two OpenAPI paths of one HTTP method put differently named {parameters} in the same place (/users/{id} and /users/{userId}/posts)
	CodeRequiredUndeclared = "OAV-005"   // OpenAPI schema lists a name in required that no property declares
	CodeErrorBodyMissing   = "OAV-006"   // OpenAPI error response (4xx, 5xx, 4XX, 5XX or default) has no application/json body schema
	CodeErrorBodyFields    = "OAV-007"   // OpenAPI error response body schema does not hold code and error as required string properties
	CodeOperationIDApps    = "OAV-008"   // two apps declare the same OpenAPI operationId (yongol/<a>/api/openapi.yaml and yongol/<b>/api/openapi.yaml)
	CodeTokenType          = "OAV-009"   // OpenAPI operation has an x-yongol-token-type that is no token type, or takes a restricted token without security
	CodePasswordMinLength  = "OAL-001"   // OpenAPI request body password field has no minLength
	CodeEmailFormat        = "OAL-002"   // OpenAPI request body email field has no format: email
	CodeKeySecurity        = "OAMFV-001" // operation security uses API keys in a way the generated server does not (manifest backend.auth.api_key), or an operation breaks the header contract of backend.auth.type tongmun
)
