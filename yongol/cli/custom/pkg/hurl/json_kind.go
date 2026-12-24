//ff:type feature=hurl type=model
//ff:what JSONKind — JSON 값의 종류(자리표시자 포함)
package hurl

// JSONKind is the kind of a JSONValue. Hurl JSON allows a bare placeholder
// wherever a value may appear.
type JSONKind string

// JSON kinds.
const (
	JSONNull        JSONKind = "null"
	JSONBool        JSONKind = "bool"
	JSONNumber      JSONKind = "number"
	JSONString      JSONKind = "string"
	JSONArray       JSONKind = "array"
	JSONObject      JSONKind = "object"
	JSONPlaceholder JSONKind = "placeholder"
)
