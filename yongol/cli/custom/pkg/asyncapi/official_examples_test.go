//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what 공식 예시 — asyncapi/spec의 예시는 공식 스키마를 통과하고, 서버 문서는 부분집합이 받지 않는 것으로 거절된다
package asyncapi

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The files in testdata are examples of github.com/asyncapi/spec (v3.1.0),
// unchanged. The kraken files name no server; with one added, the subset
// rules speak.
func TestOfficialExamples(t *testing.T) {
	const server = "\nservers: {main: {host: ws.kraken.com, protocol: wss}}\n"
	for _, tc := range []struct {
		file, add string
		want      []string
	}{
		{"rpc-server.yml", "", nil},
		{"websocket-gemini.yml", "", []string{CodeUnsupported, CodeAddress, CodeOperationName}},
		{"kraken-websocket-request-reply-multiple-channels.yml", "", []string{CodeServer}},
		{"kraken-websocket-request-reply-message-filter-in-reply.yml", "", []string{CodeServer}},
		{"kraken-websocket-request-reply-multiple-channels.yml", server, []string{CodeAddress, CodeOperationName, CodeOperationMessage, CodeUnsupported}},
		{"kraken-websocket-request-reply-message-filter-in-reply.yml", server, []string{CodeOperationName, CodeOperationMessage, CodeUnsupported}},
	} {
		src, err := os.ReadFile("testdata/" + tc.file)
		if err != nil {
			t.Fatal(err)
		}
		_, ds := parse(tc.file, []byte(string(src)+tc.add))
		got := codesOf(ds)
		if slices.Sort(got); !slices.Equal(got, slices.Sorted(slices.Values(tc.want))) {
			t.Errorf("%s%s: got %s, want %v", tc.file, strings.TrimSpace(tc.add), diagLines(ds), tc.want)
		}
	}
}
