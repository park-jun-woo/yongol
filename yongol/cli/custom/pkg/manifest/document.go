//ff:type feature=manifest type=model
//ff:what Document — 파싱한 manifest 결정(Manifest)과 원문 위치(Source)
package manifest

// Document is the parse result of one manifest.yaml: the decisions it
// declares and where each one was written.
type Document struct {
	Manifest *Manifest
	Source   *Source
}
