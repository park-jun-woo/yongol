//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateAsyncRuntime — app들이 함께 쓰는 런타임 패키지 internal/async의 파일들. 클라이언트(dials)는 연결을 갖지 않는다
package generate

import "path/filepath"

func generateAsyncRuntime(dir, module string, dials bool) error {
	type file struct{ template, name string }
	files := []file{
		{"async.go.tmpl", "async.go"},
		{"async_frame.go.tmpl", "frame.go"},
		{"async_message.go.tmpl", "message.go"},
		{"async_names.go.tmpl", "names.go"},
	}
	if dials {
		files = append(files, file{"async_contract.go.tmpl", "contract.go"})
	} else {
		files = append(files, file{"async_hub.go.tmpl", "hub.go"}, file{"async_connection.go.tmpl", "connection.go"}, file{"async_outbox.go.tmpl", "outbox.go"})
	}
	for _, f := range files {
		if err := renderTemplate(f.template, filepath.Join(dir, f.name), asyncData{Module: module, Dials: dials}); err != nil {
			return err
		}
	}
	return nil
}
