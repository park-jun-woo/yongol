//ff:func feature=features type=test control=iteration dimension=1
//ff:what Mode.doorOf — 계약이 하나면 꼴을 보지 않고, 복합이면 "대문자 낱말 /…"만 http
package features

import "testing"

func TestModeDoorOf(t *testing.T) {
	for path, want := range map[string]Door{
		"GET /posts": DoorHTTP, "POST  /posts": DoorHTTP, "FETCH /posts": DoorHTTP, "GET /": DoorHTTP,
		"tool post create": DoorCLI, "get /posts": DoorCLI, "GET posts": DoorCLI, "/posts": DoorCLI, "tool GET /x": DoorCLI, "": DoorCLI,
		"RECEIVE /ws": DoorWS, "RECEIVE  /": DoorWS, "receive /ws": DoorCLI, "RECEIVE ws": DoorCLI,
	} {
		if got := ModeMixed.doorOf(path); got != want {
			t.Errorf("mixed %q: %s, want %s", path, got, want)
		}
		if ModeHTTP.doorOf(path) != DoorHTTP || ModeCLI.doorOf(path) != DoorCLI {
			t.Errorf("one contract %q", path)
		}
	}
}
