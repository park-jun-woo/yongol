// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package asyncapi

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead             = "AAP-001"   // AsyncAPI file of an app (yongol/<app>/api/asyncapi.yaml) exists but cannot be read
	CodeSyntax           = "AAP-002"   // AsyncAPI document has a YAML syntax error, a key that is not a string, or a value JSON does not have
	CodeMultiDoc         = "AAP-003"   // AsyncAPI file holds more than one YAML document
	CodeDuplicateKey     = "AAP-004"   // AsyncAPI document gives a key twice in the same mapping
	CodeMergeKey         = "AAP-005"   // AsyncAPI document uses a YAML merge key (<<) or an alias (*name)
	CodeVersion          = "AAP-006"   // AsyncAPI document declares an asyncapi version other than 3.1.0, or none
	CodeSpec             = "AAV-001"   // AsyncAPI document element breaks the AsyncAPI 3.1.0 specification (official JSON Schema)
	CodeRef              = "AAV-002"   // AsyncAPI $ref does not resolve, or does not point to the place the specification or yongol requires
	CodeServer           = "AAV-003"   // AsyncAPI servers do not settle what this app is, or what the document says does not fit that side
	CodeUnsupported      = "AAV-004"   // AsyncAPI document uses a key or a content type outside the subset yongol reads
	CodeExtension        = "AAV-005"   // AsyncAPI document has an unknown x-yongol* key, or x-yongol-error outside a channel
	CodeSecurity         = "AAV-006"   // AsyncAPI security scheme is not http bearer, httpApiKey in a header or X509
	CodeAddress          = "AAV-007"   // AsyncAPI channel address is missing, not a fixed path, or used by another channel of the document
	CodeOperationName    = "AAV-008"   // AsyncAPI operation key is not PascalCase, or a send operation takes a name of the generated package
	CodeOperationMessage = "AAV-009"   // AsyncAPI operation or reply does not come down to one message, or a channel or message is used by no operation
	CodePayload          = "AAV-010"   // AsyncAPI message payload is missing, is not an object, or has unusable top-level properties
	CodeFrame            = "AAV-011"   // two receive messages of an AsyncAPI channel cannot be told apart by a required const property
	CodeErrorMessage     = "AAV-012"   // AsyncAPI x-yongol-error names no message of the channel, or a message generated code cannot fill
	CodeCorrelation      = "AAV-013"   // AsyncAPI correlationId is not a payload property or has no counterpart in the answer
	CodeRoute            = "AAV-014"   // two apps open AsyncAPI WebSocket connections on the same path (route_prefix + channel address)
	CodeFeature          = "FTAAV-001" // Features ops and AsyncAPI receive operations disagree
	CodeFeaturePublic    = "FTAAV-002" // Features op and AsyncAPI server disagree on whether authentication is required
	CodeEndpoint         = "AATGV-001" // AsyncAPI receive operation does not have exactly one TANGDOWN endpoint
	CodeRequest          = "AATGV-002" // TANGDOWN document reads a request key its AsyncAPI message does not supply
	CodeAnswer           = "AATGV-003" // AsyncAPI reply and the response of the TANGDOWN endpoint disagree
	CodeSend             = "AATGV-004" // TANGDOWN yongol/async statement does not fit its AsyncAPI send message
	CodeListener         = "AAMFV-001" // AsyncAPI server needs a listener or an authentication manifest.yaml does not declare
)
