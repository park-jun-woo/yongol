//ff:type feature=features type=model
//ff:what Lock — 승인 잠금(.yongol): 파일 전체 해시와 feature별 해시
package features

// Lock is the approval lock kept in <specs>/<app>/.yongol. Each hash is computed
// from the normalized model (see Hash), not from the file bytes, so
// reformatting features.yaml does not break it.
//
// Hashes keeps the legacy key: Hashes["features.yaml"] is the hash of the
// whole catalog, also when the catalog is a folder of files (the key names
// the catalog, not a file). Features holds one hash per feature id; a person approves
// features one at a time and only the changed ones need approval again.
type Lock struct {
	Hashes   map[string]string `yaml:"hashes"`
	Features map[string]string `yaml:"features"`
}
