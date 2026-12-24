//ff:type feature=external type=model
//ff:what param — do 입력 하나: kebab 입력 이름, 요청 속 자리(in)와 이름(key), JSON 종류, Usage 타입, 필수 여부
package external

// param is one input of a generated do. Input is its kebab-case name (the
// Usage in: key), In where the value goes (path, query, header, cookie,
// body for one field of the JSON body, json for the whole body, or a
// credential: bearer, basic, apikey-header, apikey-query, apikey-cookie),
// Key its name there (parameter name, JSON property, header or cookie
// name), Kind its JSON kind (string, integer, number, boolean, array,
// object, any), Type its Usage Go type and Required whether the do needs
// it.
type param struct {
	Input    string
	In       string
	Key      string
	Kind     string
	Type     string
	Required bool
}
