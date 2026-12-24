//ff:type feature=external type=model
//ff:what buildSuffixes — 파일 이름 끝에 오면 go 도구가 빌드 조건으로 읽는 낱말(test, GOOS, GOARCH)
package external

// buildSuffixes are the last words of a file name the go tool reads as a
// build constraint (_test, _<GOOS>, _<GOARCH>; the known lists of go/build,
// so later ports count too). An operation file ending in one gets _op.
var buildSuffixes = map[string]bool{
	"test": true,
	"aix":  true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true,
	"illumos": true, "ios": true, "js": true, "linux": true, "nacl": true, "netbsd": true,
	"openbsd": true, "plan9": true, "solaris": true, "wasip1": true, "windows": true, "zos": true,
	"386": true, "amd64": true, "amd64p32": true, "arm": true, "armbe": true, "arm64": true,
	"arm64be": true, "loong64": true, "mips": true, "mipsle": true, "mips64": true,
	"mips64le": true, "mips64p32": true, "mips64p32le": true, "ppc": true, "ppc64": true,
	"ppc64le": true, "riscv": true, "riscv64": true, "s390": true, "s390x": true, "sparc": true,
	"sparc64": true, "wasm": true,
}
