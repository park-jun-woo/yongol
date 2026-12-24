//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAsyncRuntime — app들이 함께 쓰는 WebSocket 런타임 패키지 internal/async의 파일들
package generate

import "path/filepath"

func generateAsyncRuntime(dir, module string) error {
	for _, f := range []struct{ template, name string }{
		{"async.go.tmpl", "async.go"},
		{"async_hub.go.tmpl", "hub.go"},
		{"async_connection.go.tmpl", "connection.go"},
		{"async_frame.go.tmpl", "frame.go"},
		{"async_message.go.tmpl", "message.go"},
		{"async_outbox.go.tmpl", "outbox.go"},
		{"async_names.go.tmpl", "names.go"},
	} {
		if err := renderTemplate(f.template, filepath.Join(dir, f.name), asyncData{Module: module}); err != nil {
			return err
		}
	}
	return nil
}
