//ff:func feature=manifest type=util control=sequence
//ff:what appBlockValue — app 블록이 될 수 있는 값인지: 매핑이거나 빈 값(null)
package manifest

import "gopkg.in/yaml.v3"

// appBlockValue reports whether val can be an app block: a mapping, or an
// empty value (admin: with nothing after it), which inherits everything.
func appBlockValue(val *yaml.Node) bool {
	return val.Kind == yaml.MappingNode || (val.Kind == yaml.ScalarNode && val.Tag == "!!null")
}
