//ff:func feature=features type=test-helper control=sequence
//ff:what splitExample — 사양 예시(exampleFeatures)를 폴더 파일 둘로 나눈 것(이름 순서가 원문 순서와 반대, 하위 폴더)
package features

// splitExample is exampleFeatures split into a folder: the account
// feature and its table first (by file name), the post feature and its
// tables in a sub-directory. Line numbers matter
// to the tests that use it.
func splitExample() map[string]string {
	return map[string]string{
		"a_account.yaml": `tables:
  users:
    name: 사용자
    has_many: [posts]
features:
  - id: account
    name: 계정
    desc: 가입하고 로그인한다
    ops:
      - op: Signup
        path: POST /api/v1/users
        desc: 가입한다
        data: {users: C}
        public: true
      - op: Health
        path: GET /api/v1/health
        desc: 서버가 살아 있는지 본다
`,
		"market/post.yaml": `# 판매글
tables:
  post_images:
    belongs_to: [posts]
    name: 판매글 사진
  posts:
    name: "판매글"
    has_many: [post_images]
    belongs_to: [users]
    states: {판매중: [예약중], 예약중: [거래완료, 판매중], 거래완료: []}
features:
  - id: post
    name: 판매글
    desc: 판매자가 물건을 올리고, 구매자가 동네 피드에서 본다
    ops:
      - op: ListPosts
        path: GET /api/v1/posts
        desc: 동네 판매글을 본다
        data: {posts: R}
        public: true
      - op: CreatePost
        path: POST /api/v1/posts
        desc: 판매글을 올린다
        data: {post_images: C, posts: C}
`,
	}
}
