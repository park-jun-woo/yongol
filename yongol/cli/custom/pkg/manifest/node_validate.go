//ff:func feature=manifest type=rule control=sequence
//ff:what node.Validate — 이름 없는 노드를 거부한다
package manifest

import "errors"

// Validate rejects a node without a name.
func (n node) Validate() error {
	if n.Name == "" {
		return errors.New("manifest check: graph node without a name")
	}
	return nil
}
