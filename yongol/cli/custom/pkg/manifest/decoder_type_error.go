//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.typeError — 기대한 YAML 종류와 실제 노드를 적은 타입 진단
package manifest

import "gopkg.in/yaml.v3"

// typeError reports that n is not what path expects (kindAt).
func (d *decoder) typeError(n *yaml.Node, path, want string) {
	d.report(n, CodeType, describe(path)+" must be "+want+", got "+kindAt(n, path))
}
