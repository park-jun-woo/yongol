//ff:type feature=features type=model
//ff:what pathRef — op path 하나(적힌 키 경로, 값, 문)
package features

// pathRef is one path of an op: the key path it is written at
// ("features[0].ops[2].path", or "….path[1]" in a list), its text and the
// door it belongs to.
type pathRef struct {
	Key  string
	Path string
	Door Door
}
