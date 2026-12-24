//ff:func feature=opencli type=parser control=sequence
//ff:what decode — YAML을 한 번만 해석하고 같은 JSON으로 표준 검증, 공식 모델과 x-tangdown 확장을 함께 읽는다
package opencli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/bcdxn/opencli/codec"
	"github.com/bcdxn/opencli/validate"
	"gopkg.in/yaml.v3"
)

func decode(path string, data []byte) (*Document, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("expected one OpenCLI document")
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	if err := validate.ValidateJSON(encoded); err != nil {
		return nil, err
	}
	tree, err := codec.UnmarshalJSON(encoded)
	if err != nil {
		return nil, err
	}
	if tree.Commands == nil {
		return nil, fmt.Errorf("commands must include a runnable action")
	}
	doc := &Document{Path: path, Info: tree.Info, Global: tree.Global}
	commands, ok := raw["commands"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected a commands map")
	}
	if err := doc.appendTree(tree.Commands, commands); err != nil {
		return nil, err
	}
	if len(commands) > 0 {
		return nil, fmt.Errorf("two command keys resolve to the same command path")
	}
	return doc, nil
}
