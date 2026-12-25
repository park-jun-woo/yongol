//ff:type feature=manifest type=model
//ff:what Mobile — app 블록의 mobile: 생성할 모바일 플랫폼·앱 식별자·접속할 서버의 기준 주소
package manifest

// Mobile is <app>.mobile: the phone apps generated for the app. Every key
// is required; without the block no phone app is generated.
type Mobile struct {
	Targets       []string `yaml:"targets"`        // android, ios: one or both, each once
	ApplicationID string   `yaml:"application_id"` // reverse domain name (com.example.phone)
	Origin        string   `yaml:"origin"`         // https://host[:port] of the server
}
