//ff:func feature=asyncapi type=parser control=sequence
//ff:what compile — JSON Schema draft-07 문서 하나를 컴파일한다(바깥 스키마는 읽지 않는다)
package asyncapi

import "github.com/santhosh-tekuri/jsonschema/v6"

func compile(url string, doc any) (*jsonschema.Schema, error) {
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft7)
	c.UseLoader(jsonschema.SchemeURLLoader{})
	if err := c.AddResource(url, doc); err != nil {
		return nil, err
	}
	return c.Compile(url)
}
