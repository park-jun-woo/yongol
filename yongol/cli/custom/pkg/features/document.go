//ff:type feature=features type=model
//ff:what Document — features 카탈로그(파일 하나 또는 폴더를 합친 것, 테이블 표시·관계·상태와 사용자 관점 기능 목록)와 원문 위치
package features

// Document is the parse result of the features catalog (one file, or
// the files of a folder merged): the tables the features touch (shown to
// people by display name) and the features, each a group of OpenAPI
// operations. Source records where each key was written; it is not part
// of the declaration and never enters a hash.
type Document struct {
	Tables   map[string]Table `yaml:"tables"`   // DDL table name → display name, relations, states
	Features []Feature        `yaml:"features"` // in source order (the order people see)
	Mode     Mode             `yaml:"-"`        // how op paths are read, set from the contracts manifest.yaml declares
	Source   *Source          `yaml:"-"`
}
