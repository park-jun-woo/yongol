//ff:func feature=manifest type=test control=sequence
//ff:what mb01BuiltinBackend — 지원하지 않는 backend 값(R-46 kafka, 대문자)이 걸린다
package manifest

import "testing"

func TestMb01BuiltinBackend(t *testing.T) {
	expectFindings(t, mb01BuiltinBackend(testInput(t, "session:\n  backend: memory\ncache:\n  backend: postgres\nqueue:\n  backend: postgres\nfile:\n  backend: local\n")))
	expectFindings(t, mb01BuiltinBackend(testInput(t, "session:\n  backend: redis\ncache:\n  backend: Memory\nqueue:\n  backend: kafka\nfile:\n  backend: gcs\n")), "session.backend", "cache.backend", "queue.backend", "file.backend")
	expectFindings(t, mb01BuiltinBackend(testInput(t, "queue:\n  backend: Postgres\nsession: {}\nfile:\n  backend: \"\"\n")), "queue.backend")
	expectFindings(t, mb01BuiltinBackend(testInput(t, "kind: Project\n")))
}
