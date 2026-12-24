//ff:func feature=features type=test-helper control=sequence
//ff:what exampleFeatures — 사양 예시(판매글·사진·사용자, feature 둘)의 features.yaml 원문. 단독 규칙 진단 0
package features

// exampleFeatures is a valid features.yaml with every field in use. Line
// numbers matter to the tests that use it.
func exampleFeatures() string {
	return `tables:
  posts:
    name: 판매글
    has_many: [post_images]
    belongs_to: [users]
    states: {판매중: [예약중], 예약중: [판매중, 거래완료], 거래완료: []}
  post_images:
    name: 판매글 사진
    belongs_to: [posts]
  users:
    name: 사용자
    has_many: [posts]
features:
  - id: post
    name: 판매글
    desc: 판매자가 물건을 올리고, 구매자가 동네 피드에서 본다
    ops:
      - op: CreatePost
        path: POST /api/v1/posts
        desc: 판매글을 올린다
        data: {posts: C, post_images: C}
      - op: ListPosts
        path: GET /api/v1/posts
        desc: 동네 판매글을 본다
        data: {posts: R}
        public: true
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
`
}
