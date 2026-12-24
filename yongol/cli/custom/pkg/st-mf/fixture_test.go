//ff:func feature=stmf type=test-helper control=sequence
//ff:what fixture — 시험용 예시 원문(manifest, blog 프런트, blog OpenAPI)을 조각으로 엮는다. 로그인 action·보호 op ListPosts·공개 op Login이 있는 OpenAPI
package stmf

// fixture joins a test example: the manifest, the blog frontend (pages
// written as in the stml examples) and an OpenAPI document with a public
// Login (its response has access_token and refresh_token), a protected
// ListPosts and a protected Logout.
func fixture(manifest, frontend string) string {
	return "=== manifest.yaml\n" + manifest + "=== blog/frontend\n" + frontend +
		"<!-- components/login-form.yaml -->\nevents:\n  submit:\n    type: object\n    properties:\n      email: {type: string}\n    required: [email]\n" +
		"<!-- components/login-form.tsx -->\nexport function LoginForm() { return null }\n" +
		"<!-- components/post-list.yaml -->\nprops:\n  posts: {type: array, items: {type: string}}\nrequired: [posts]\n" +
		"<!-- components/post-list.tsx -->\nexport function PostList() { return null }\n" +
		"<!-- components/app-header.yaml -->\nprops: {}\n" +
		"<!-- components/app-header.tsx -->\nexport function AppHeader() { return null }\n" +
		"=== blog/api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: blog, version: \"1\"}\nsecurity:\n  - bearerAuth: []\npaths:\n" +
		"  /login:\n    post:\n      operationId: Login\n      security: []\n      requestBody:\n        required: true\n        content:\n          application/json:\n            schema: {type: object, properties: {email: {type: string}}, required: [email]}\n" +
		"      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {type: object, properties: {access_token: {type: string}, refresh_token: {type: string}}}\n" +
		"  /logout:\n    post:\n      operationId: Logout\n      responses:\n        \"204\": {description: ok}\n" +
		"  /posts:\n    get:\n      operationId: ListPosts\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {type: array, items: {type: string}}\n" +
		"components:\n  securitySchemes:\n    bearerAuth: {type: http, scheme: bearer}\n"
}
