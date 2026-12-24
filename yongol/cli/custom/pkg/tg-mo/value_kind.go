//ff:type feature=tgmo type=model
//ff:what valueKind — do 인자 값이 생성 다리·model do를 지나 convert.Fit에 닿을 때의 JSON 꼴(모르면 빈 값)
package tgmo

// valueKind is the JSON shape a do argument's value has when the
// generated model do hands it to convert.Fit, traced from its source: the
// OpenAPI schema (request, query), the manifest claims (current-claim),
// the client root, a model do result (DDL column), or the literal itself.
// valueUnknown means the source was not traced to the end; such a value
// is not judged. valueRoot is a whole reserved root (an object).
type valueKind string

// The value kinds. valueNumber is a JSON number that may have a fraction
// (OpenAPI number, a float or numeric column, a literal with '.' or 'e');
// valueInteger one that has none (convert.Plain makes it int64).
const (
	valueUnknown valueKind = ""
	valueNull    valueKind = "null"
	valueString  valueKind = "string"
	valueInteger valueKind = "integer"
	valueNumber  valueKind = "number"
	valueBool    valueKind = "boolean"
	valueObject  valueKind = "object"
	valueArray   valueKind = "array"
	valueRoot    valueKind = "whole reserved root"
)
