//ff:type feature=hurl type=model
//ff:what ValueKind — Value의 종류(리터럴, 문자열 템플릿, 본문 형식 등)
package hurl

// ValueKind is the kind of a Value.
type ValueKind string

// Value kinds.
const (
	KindNull        ValueKind = "null"
	KindBool        ValueKind = "bool"
	KindInteger     ValueKind = "integer"
	KindFloat       ValueKind = "float"
	KindString      ValueKind = "string"      // "..." or `...`
	KindMultiline   ValueKind = "multiline"   // ```lang ... ```
	KindPlaceholder ValueKind = "placeholder" // bare {{expr}}
	KindRegex       ValueKind = "regex"       // /pattern/
	KindFile        ValueKind = "file"        // file,path;
	KindHex         ValueKind = "hex"         // hex,digits;
	KindBase64      ValueKind = "base64"      // base64,text;
	KindJSON        ValueKind = "json"        // JSON body
	KindXML         ValueKind = "xml"         // XML body
	KindDuration    ValueKind = "duration"    // option duration, e.g. 500ms
)
