//ff:func feature=asyncapi type=parser control=sequence
//ff:what mustCompile — 패키지에 든 스키마를 컴파일한다. 실패하면 빌드가 잘못된 것이라 panic
package asyncapi

import "github.com/santhosh-tekuri/jsonschema/v6"

func mustCompile(url string, doc any) *jsonschema.Schema {
	s, err := compile(url, doc)
	if err != nil {
		panic(err)
	}
	return s
}
