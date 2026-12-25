//ff:func feature=generate type=parser control=sequence
//ff:what markHTML — 명세 파일 하나의 HTML 문자열 스키마에 x-go-type: string을 더한 원문을 준다(더할 것이 없으면 nil)
package generate

import (
	"bytes"

	"gopkg.in/yaml.v3"
)

// markHTML returns data with x-go-type: string added to every text/html
// string schema, or nil when there is nothing to add.
func markHTML(data []byte) ([]byte, error) {
	if !bytes.Contains(data, []byte("contentMediaType")) || !bytes.Contains(data, []byte("html")) {
		return nil, nil
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	changed, err := markHTMLNode(&doc, false)
	if err != nil || !changed {
		return nil, err
	}
	return yaml.Marshal(&doc)
}
