//ff:type feature=features type=model
//ff:what opRef — 검사용으로 펼친 op 하나(키 경로와 속한 feature id)
package features

// opRef is one op flattened out of its feature for the detectors: its key
// path ("features[0].ops[2]"), the op and the id of its feature.
type opRef struct {
	Path    string
	Op      Op
	Feature string
}
