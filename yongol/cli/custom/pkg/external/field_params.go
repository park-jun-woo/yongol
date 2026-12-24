//ff:func feature=external type=generator control=iteration dimension=1
//ff:what fieldParams — JSON 객체 본문의 최상위 속성마다 입력 하나(이름순). 이름이 kebab이 안 되거나 겹치면 ok=false
package external

import (
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
)

// fieldParams makes one input per top-level property of the object schema
// ref, properties sorted: in body, key the property name, required when
// the body is required and the schema lists the property as required. ok
// is false when ref is no object with properties, or a property name gives
// no input name or one already taken (by params or another property).
func fieldParams(ref *openapi3.SchemaRef, bodyRequired bool, params []param) (fields []param, ok bool) {
	if ref == nil || ref.Value == nil || schemaKind(ref) != "object" || len(ref.Value.Properties) == 0 {
		return nil, false
	}
	s := ref.Value
	taken := map[string]bool{}
	for _, p := range params {
		taken[p.Input] = true
	}
	required := map[string]bool{}
	for _, name := range s.Required {
		required[name] = true
	}
	names := make([]string, 0, len(s.Properties))
	for name := range s.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		input, err := kebabInput(name)
		if err != nil || taken[input] {
			return nil, false
		}
		taken[input] = true
		kind := schemaKind(s.Properties[name])
		fields = append(fields, param{Input: input, In: "body", Key: name, Kind: kind, Type: usageType(kind), Required: bodyRequired && required[name]})
	}
	return fields, true
}
