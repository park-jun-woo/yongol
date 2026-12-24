//ff:type feature=manifest type=model
//ff:what Manifest — manifest.yaml 최상위 결정(메타데이터, features 카탈로그 위치, 역할 어휘, 백엔드, 프런트엔드, 내장 백엔드, app 블록)
package manifest

// Manifest holds exactly what manifest.yaml declares. Unset optional values
// stay at their zero value (nil pointer, empty string); defaults are applied
// only by Resolve, never stored here.
type Manifest struct {
	Extends    string          `yaml:"extends"`
	APIVersion string          `yaml:"apiVersion"`
	Kind       string          `yaml:"kind"`
	Metadata   Metadata        `yaml:"metadata"`
	Features   string          `yaml:"features"` // features catalog: one .yaml file or a folder, relative to each app folder specs/<app>/
	Roles      []Role          `yaml:"roles"`    // role vocabulary of every app (required; roles: [] when only guest, signed and admin are used)
	Backend    Backend         `yaml:"backend"`
	Frontend   *Frontend       `yaml:"frontend"`
	Deploy     *Deploy         `yaml:"deploy"`
	Session    *BuiltinBackend `yaml:"session"`
	Cache      *BuiltinBackend `yaml:"cache"`
	Queue      *BuiltinBackend `yaml:"queue"`
	File       *FileBackend    `yaml:"file"`
	Authz      *Authz          `yaml:"authz"`

	// Apps holds the app blocks: every other root key that is a lower-case
	// kebab name (admin:, public: …) is the block of the app folder
	// specs/<name>/ (the decoder fills it; no yaml tag). An app folder
	// without a block takes the root values (Effective.App).
	Apps map[string]*App `yaml:"-"`
}
