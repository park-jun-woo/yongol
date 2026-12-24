//ff:type feature=manifest type=model
//ff:what BuiltinBackend — session/cache/queue 구현 선택(postgres | memory)
package manifest

// BuiltinBackend is the session, cache or queue block.
type BuiltinBackend struct {
	Backend string `yaml:"backend"` // postgres | memory
}
