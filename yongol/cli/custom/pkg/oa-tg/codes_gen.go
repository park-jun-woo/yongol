// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package oatg

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeOATGV001 = "OATGV-001" // operation document reads request or query at a name that is no parameter or request body property of its operation
	CodeOATGV002 = "OATGV-002" // response do of an operation document writes a body key that is no property of the response schema it answers with
	CodeOATGV003 = "OATGV-003" // response do of an operation document answers with a status its operation does not declare, or sends a JSON body where the declared response has none
	CodeOATGV004 = "OATGV-004" // rejection do (errors Response) of an operation document uses a code its operation does not declare, or declares without an application/json body schema
	CodeOATGV005 = "OATGV-005" // response do of an operation document leaves out a property the response schema it answers with requires
	CodeOATGV006 = "OATGV-006" // response do of an operation document writes a value whose type (or string format) does not fit the response schema property it fills
	CodeOATGL001 = "OATGL-001" // request input (parameter or request body property) an operation declares is read by no TANGDOWN document of its operation
)
