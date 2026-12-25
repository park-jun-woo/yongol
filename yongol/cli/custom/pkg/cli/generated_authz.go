//ff:func feature=cli type=util control=sequence
//ff:what generatedAuthz — 같은 이름의 사용자 JSON을 보호하기 위해 기존 인가 목록 형식인지 확인한다
package cli

import (
	"encoding/json"
	"io"
	"os"
)

func generatedAuthz(file string) bool {
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	var doc struct {
		Schema     string `json:"schema"`
		Service    string `json:"service"`
		Operations []struct {
			Method      string `json:"method"`
			Path        string `json:"path"`
			OperationID string `json:"operation_id"`
		} `json:"operations"`
	}
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	return dec.Decode(&doc) == nil && dec.Decode(new(any)) == io.EOF &&
		doc.Schema == "yongol-authz/v1" && doc.Service != "" && len(doc.Operations) > 0
}
