//ff:func feature=features type=test-helper control=sequence
//ff:what reformattedFeatures — exampleFeatures와 뜻은 같고 꼴만 다른 원문(키·feature·op·목록 순서, 시작 상태 밖의 상태 순서, null 종료 상태, 흐름 꼴, 따옴표, 주석, 빈 data)
package features

// reformattedFeatures declares what exampleFeatures declares, written
// differently: keys, features, ops and set-like lists reordered, flow and
// block styles swapped, quotes and comments added, and an explicit empty
// data. Every hash must come out the same.
func reformattedFeatures() string {
	return `# 같은 뜻, 다른 꼴
features:
- ops:
  - {path: "GET /api/v1/health", op: Health, desc: 서버가 살아 있는지 본다, data: {}}
  - public: true
    data:
      users: "C"
    desc: '가입한다'
    path: POST /api/v1/users
    op: Signup
  desc: 가입하고 로그인한다
  name: 계정
  id: account
- id: "post"
  ops:
  - op: ListPosts
    public: true
    path: GET /api/v1/posts
    desc: 동네 판매글을 본다
    data: {posts: R}
  - data:
      post_images: C
      posts: C
    op: CreatePost
    desc: 판매글을 올린다
    path: POST /api/v1/posts
    public: false
  desc: "판매자가 물건을 올리고, 구매자가 동네 피드에서 본다"
  name: 판매글
tables:
  users: {has_many: [posts], name: 사용자}
  post_images: {belongs_to: [posts], name: 판매글 사진}
  posts:
    states:
      판매중:
      - 예약중
      # 키 순서는 첫 키(시작 상태)만 뜻이 있다
      거래완료: ~
      예약중: ["거래완료", 판매중]
    belongs_to: [users]
    has_many: [post_images]
    name: 판매글
`
}
