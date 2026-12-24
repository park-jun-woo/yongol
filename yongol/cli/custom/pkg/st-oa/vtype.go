//ff:type feature=stoa type=model
//ff:what vtype — 값 형 하나(JSON 형 이름들, null 허용, 배열 항목 형, URL 글자, 리터럴 null). nil 포인터는 알 수 없는 형
package stoa

// vtype is the type of a value or of what takes it, as far as STML and
// OpenAPI tell. A nil *vtype is unknown and matches anything.
type vtype struct {
	Kinds    []string // JSON types: string integer number boolean object array (never null)
	Nullable bool     // null is accepted (type list with null, or nullable)
	Item     *vtype   // items of an array; nil when unknown
	URL      bool     // a route or query value: text the generator converts for a scalar parameter
	Null     bool     // the literal null
}
