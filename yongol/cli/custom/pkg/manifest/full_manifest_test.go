//ff:func feature=manifest type=test-helper control=sequence
//ff:what fullManifest — 예제 manifest를 줄인 시험용 YAML(줄 번호를 위치 단언에 쓴다)
package manifest

// fullManifest is a trimmed example manifest. The line numbers in the
// comments are asserted by the position tests; keep them in step.
func fullManifest() string {
	return "" +
		"apiVersion: yongol/v1\n" + // 1
		"kind: Project\n" + // 2
		"metadata:\n" + // 3
		"  name: myapp\n" + // 4
		"backend:\n" + // 5
		"  lang: go\n" + // 6
		"  http:\n" + // 7
		"    port: 8080\n" + // 8
		"    trusted_proxies:\n" + // 9
		"      - \"127.0.0.1/32\"\n" + // 10
		"      - \"::1/128\"\n" + // 11
		"  rate_limit:\n" + // 12
		"    Login:\n" + // 13
		"      rate: 5\n" + // 14
		"      period: \"1m\"\n" + // 15
		"  auth:\n" + // 16
		"    type: jwt\n" + // 17
		"    secret_env: JWT_SECRET\n" + // 18
		"    claims:\n" + // 19
		"      ID: id:int64\n" + // 20
		"      Email: email:string\n" + // 21
		"    user_table: users\n" + // 22
		"    access_token_ttl: 15m\n" + // 23
		"  observability:\n" + // 24
		"    metrics:\n" + // 25
		"      buckets: [0.1, 1, 5]\n" + // 26
		"    tracing:\n" + // 27
		"      enabled: true\n" + // 28
		"      sample_rate: 0.5\n" + // 29
		"frontend:\n" + // 30
		"  lang: typescript\n" + // 31
		"admin:\n" + // 32
		"  route_prefix: /admin\n" + // 33
		"  domains: [admin.example.com]\n" // 34
}
