# 용골에서 TANGDOWN 사용하기

계약이 OpenAPI, OpenCLI, AsyncAPI 가운데 무엇이든 앱의 `services/` 아래에 문서를 둔다. 하위 폴더 깊이와 업무·사안·시스템의 배치는 자유다. 상대 참조는 해당 문서의 폴더를 기준으로 같은 앱의 `services/` 안에서 해결한다.

`manifest.yaml`의 `backend.tangdown`에서 한국어(`ko`) 또는 영어(`en`)를 선택한다. 문법과 논증 그래프 검증은 TANGDOWN이 담당한다. TANGDOWN 문법의 기준은 tangcore의 TANGEUL.ko.md와 TANGEUL.en.md다.

- `yongl tangdown check`는 문서 위치와 참조 경계를 확인하고 패키지별 TANGDOWN 진단을 전달한다.
- `yongl check`는 여기에 명령·API·메시지·features·모델·사용자 함수 등 다른 명세와의 연결을 대조한다. 명세에 선언한 진입점은 구현해야 한다. 내부 업무를 모두 외부 진입점으로 등록할 필요는 없다.
- `yongl gen`은 서비스 폴더별로 패키지를 생성한다. 다른 Go 패키지에서 제공하는 함수는 해당 패키지에서 접근 가능해야 한다.

## 구독 사안 원문

메시지 수신자가 등록할 구독 지침은 각 파일이 독립된 한국어 문서다. 예를 들어 `cli/custom/pkg/home/subscriptions/decision.md`에 다음과 같이 작성한다.

```markdown
## tangdown:주제
- 이 문서는 `policy` 의 `Subscription` 이다
## tangdown:참조
- `비교` 는 `tangstd/expression` 에서 참조한다
## tangdown:규칙
- `결정 요청` 은 {value: 맥락["payload"]["type"], target: "decision_required"} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다
## tangdown:사안
- `수신` 의 경우에
  1. `결정 요청` 은 일반 규칙이다
```

바로 위 `home` 패키지에서 원문을 내장한다.

```go
package home

import _ "embed"

//go:embed subscriptions/decision.md
var decisionRule string
```

- 프로젝트 전체를 대상으로 `yongl check yongol`을 실행한다. 서비스 전용 검사인 `yongl tangdown check`의 입력 경로는 그대로다.
- 파일마다 `policy.Subscription`에 `수신` 사안 하나와 `비교`로 참조하는 `tangstd/expression`의 `Equals`, `IsTrue`, `HasKey` 규칙만 허용한다. 업무·시스템과 일반 서비스 문서는 여기에 둘 수 없다. 등록 시 메시지 서버가 인자, 크기, 권한 등 전달 계약을 추가로 확인한다.
- `yongl gen yongol artifacts`는 원문을 `artifacts/backend/pkg/home/subscriptions/decision.md`에 그대로 복사한다. 앱의 서비스 코드로 컴파일하지 않는다.

## 내장 참조

| 경로 | 함수 | 쓸 수 있는 프로젝트 |
|---|---|---|
| `yongol/model` | sqlc 쿼리마다 do 하나(이름은 쿼리 이름) | 모델 쿼리가 있을 때 |
| `yongol/serve` | do `Run`(입력·출력 없음): 프로젝트의 서버를 띄우고 종료 신호까지 막는다 | `backend.controller`에 `opencli`와 서버 계약(`openapi`, `asyncapi`)이 함께 있을 때 |
| `yongol/async` | send 오퍼레이션마다 do 하나(이름은 오퍼레이션 이름). 서버면 `{to, payload}`를 받아 `sent`를, 클라이언트면 `{payload}`를 받아 `frame`을 낸다. 클라이언트에는 `{address}`를 받아 `receive`와 `send`를 내는 `Frames`가 더 있다 | app의 `api/asyncapi.yaml`이 `ws`·`wss` 문서이고, manifest가 `asyncapi`를 선언했거나 업무가 `Frames`를 부를 때(asyncapi GRAMMAR.md 3절) |
| `yongol/apikey` | do `New`(입력 없음): API 키를 만들어 `key`(원문)와 `hash`(저장할 값)를 낸다 | manifest에 `backend.auth.api_key`가 있고 서버 계약(`openapi`, `asyncapi`)이 있을 때 |
| `yongol/oidc` | do `Start`(`location`을 낸다)와 `Finish`(`{code, state}`를 받아 `identity`를 낸다): 외부 OpenID Connect 로그인 | manifest에 `backend.auth.oidc`가 있을 때 |
| `yongol/mfa` | 2단계 인증의 do 일곱(아래 표) | manifest `backend.auth.mfa`를 켰을 때 |

`yongol/serve`를 쓸 수 없는 프로젝트에서 참조하면 YGV-034다. 쓰는 법은 opencli GRAMMAR.md의 "서버를 띄우는 명령"에 있다. `yongol/async`는 app마다 다르며 `ws`·`wss` 문서가 없는 app에서 참조하면 YGV-034다(asyncapi GRAMMAR.md 10절). `yongol/apikey`와 `yongol/oidc`도 manifest에 그 블록이 없으면, `yongol/mfa`도 2단계 인증이 꺼져 있으면 YGV-034다. 쓰는 법은 manifest GRAMMAR.md의 "API 키", "외부 로그인", "2단계 인증"에 있다.

`yongol/mfa`의 do:

| do | 입력 | 출력 | 하는 일 |
|---|---|---|---|
| `Next` | `claims` | `next`, `token` | 비밀번호를 확인한 다음 할 일. `next`는 `mfa_pending`(코드 확인), `mfa_setup`(필수 역할인데 미등록), `access`(끝) 가운데 하나다. 앞의 둘이면 `token`이 그 단계의 제한 토큰이고, `access`면 업무가 `IssueToken`으로 발급한다 |
| `Verify` | `claims`, `code` | `failed`, `claims` | 인증 앱 코드를 확인한다. 시도를 세고, 상한을 넘으면 잠근다 |
| `UseBackupCode` | `claims`, `code` | `failed`, `claims` | 복구 코드 하나를 쓴다. 시도는 `Verify`와 함께 센다 |
| `Start` | `claims` | `enabled`, `secret`, `otpauth-uri` | 새 비밀을 만들어 등록을 시작한다. 이미 켜졌으면 `enabled`만 참이다 |
| `Confirm` | `claims`, `code` | `failed`, `backup-codes`, `claims` | 첫 코드로 등록을 마치고 복구 코드를 낸다 |
| `RegenerateBackupCodes` | `claims` | `backup-codes` | 복구 코드를 모두 바꾼다 |
| `Disable` | `claims` | 없음 | 비밀과 복구 코드를 지운다 |

- 입력 `claims`는 `backend.auth.claims`의 키로 쓴 객체이거나 `맥락["current-claim"]`이다. 객체로 쓰면 키를 TGMFV-003이 검사한다. `Next`의 `claims`에는 사용자 키와 역할이 있어야 한다.
- 로그인을 마친 토큰은 출력 `claims`로 발급한다. 2단계 표시가 여기에만 들어 있다. 실패하면 `claims`는 비어 있다.
- 2단계 op는 제한 토큰의 클레임을 그대로 믿지 말고 사용자를 다시 읽어 `claims`를 만든다. 그 사이 역할이 바뀌거나 계정이 없어졌을 수 있다.
- 틀린 코드, 다 쓴 코드, 잠김, 등록하지 않은 사용자는 모두 `failed`다. 사용자에게 어느 것인지 알리지 않는다.
- `RegenerateBackupCodes`와 `Disable`은 코드를 묻지 않는다. 먼저 `Verify`로 코드를 확인한다. 필수 역할 사용자가 `Disable`한 뒤에도 이미 받은 토큰은 만료될 때까지 통하고, 다음 로그인은 등록부터 한다.
- `secret`, `otpauth-uri`, `backup-codes`는 응답에 한 번만 싣고 저장하거나 기록하지 않는다.

```tangdown
- `VerifyMFA` 을 한다면
  1. `current-claim` 은 필수다
  2. {id: 맥락["current-claim"]["id"]} 로 `모델`.`UserFindByID` 해서 {result: 맥락["users"]} 에 쓴다
  3. `VerifyMFA 계정 확인` 이 아니면 {code: 401, message: "Invalid code"} 로 `error`.`Response` 한다
  4. {claims: {id: 맥락["users"]["id"], email: 맥락["users"]["email"], role: 맥락["users"]["role"]}, code: 맥락["request"]["code"]} 로 `mfa`.`Verify` 해서 {failed: 맥락["mfa"]["failed"], claims: 맥락["mfa"]["claims"]} 에 쓴다
  5. `VerifyMFA 실패` 면 {code: 401, message: "Invalid code"} 로 `error`.`Response` 한다
  6. {claims: 맥락["mfa"]["claims"]} 로 `인증`.`IssueToken` 해서 {access-token: 맥락["token"]} 에 쓴다
  7. {access-token: 맥락["token"]} 로 `response`.`JSON` 한다
```

필요한 표와 쿼리, 트랜잭션, 남는 위험은 manifest GRAMMAR.md의 "2단계 인증"에 있다.

서버에서 `yongol/async`의 do가 보내는 WebSocket 프레임은 업무의 트랜잭션이 커밋한 뒤에 부른 순서대로 나간다. 순서는 한 트랜잭션 안에서만 정해진다. 롤백하거나 커밋에 실패하면 나가지 않는다. 트랜잭션이 없으면 바로 나간다. `큐`.`Publish`는 프로세스 안 메모리 큐에 넣는 것이라 이와 별개다. 메모리 큐는 롤백을 따라갈 수 없으므로 트랜잭션 안에서 부르면 오류다.

## 맥락 루트

업무가 HTTP 요청으로 불리든 명령이나 WebSocket 메시지로 불리든 루트의 이름과 뜻은 같다.

| 루트 | HTTP | 명령 | WebSocket 메시지 |
|---|---|---|---|
| `request` | 경로·본문 필드 | 위치 인자·플래그 | payload의 최상위 속성 |
| `query` | 쿼리·헤더 | 플래그 | 없음 |
| `current-claim` | 토큰의 클레임 | 없음 | 연결을 연 토큰의 클레임 |
| `client` | `ip`, `user-agent` | 없음 | `ip`, `user-agent`, `connection`(연결 id). 클라이언트 인증서가 있으면 `cert-uri`(URI SAN이 정확히 하나일 때 그 값, 아니면 빈 문자열), `cert-sha256`(인증서 DER의 SHA-256, 소문자 16진수), `cert-subject` |

API 키로 온 요청이나 연결이면 `current-claim`은 키 주인의 클레임에 `api-key-id`와 `scopes`를 더한 것이다. 둘은 키를 받는 op에서만 읽는다(TGMFV-001).

`message`는 큐 처리기에만 있다. 두 길로 나가는 op의 문서는 하나이고 두 계약의 대조를 모두 통과해야 한다. 그래서 읽는 `request` 키는 양쪽에 다 있어야 한다.

## 또는으로 묶기

사안 하나는 주장 하나를 판정한다. 무효 관계를 따라가면 모든 규칙이 하나뿐인 최종 일반 규칙에 닿아야 한다. **일반 규칙 둘을 나란히 적는 것은 "또는"이 아니다.** 서로 연결되지 않은 최종 주장이 둘이 되어 TGV-027로 거절된다(`yongl explain TGV-027`).

"A 또는 B이면 성립한다"는 이렇게 쓴다.

1. 항상 참인 규칙 하나를 일반 규칙으로 둔다. 이것이 최종 주장이다.
2. 항상 참인 예외 규칙 하나가 그 주장을 무효로 한다. 그래서 A와 B가 모두 아니면 사안은 성립하지 않는다.
3. A와 B를 각각 예외 규칙으로 두고 2의 예외를 무효로 한다. 하나라도 참이면 최종 주장이 살아나 사안이 성립한다.

일반 규칙은 `IsTrue`에 `true`를, 이를 무효로 하는 예외 규칙은 `IsNotTrue`에 `false`를 준다. 두 규칙의 이름이 달라도 같은 함수에 같은 입력을 주면 실행할 때 한 규칙으로 취급되어 자기 자신을 무효로 하는 순환이 생길 수 있다. 검사와 생성이 통과해도 사안 실행까지 확인한다.

아래 `전달 불확실`은 접수를 확인하지 못했거나 기대 목록이 확정되지 않았으면 성립한다.

```markdown ok services/delivery/DeliveryChecks.md
# 전달 판정

## tangdown:주제
- 이 문서는 `delivery` 의 `DeliveryChecks` 이다

## tangdown:참조
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `불확실 후보` 는 {value: true} 를 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `불확실 근거 없음` 은 {value: false} 를 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `접수 미확인` 은 {value: 맥락["delivery"]["accepted"]} 를 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `목록 미확정` 은 {value: 맥락["delivery"]["expected-known"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안
- `전달 불확실` 의 경우에
  1. `불확실 후보` 는 일반 규칙이다
  2. `불확실 근거 없음` 은 예외 규칙이다
  3. `접수 미확인` 은 예외 규칙이다
  4. `목록 미확정` 은 예외 규칙이다
  5. `불확실 근거 없음` 이면 `불확실 후보` 무효다
  6. `접수 미확인` 이면 `불확실 근거 없음` 무효다
  7. `목록 미확정` 이면 `불확실 근거 없음` 무효다
```

반대로 "A 또는 B이면 성립하지 않는다"는 A와 B가 각각 일반 규칙을 바로 무효로 하면 된다(아래 `PlaceOrder`의 `요청 확인`). 서로 독립된 두 주장은 사안을 나눈다.

## 서비스 작성 예시

각 코드 블록의 첫 줄에 표기한 파일 경로는 예시다. 맥락 키와 함수의 입력은 실제 호출자와 맞춰야 한다.

### services/posts.md

```markdown ok services/posts.md
# 게시글 — 권한과 상태 전이

행은 op 문서가 `맥락["posts"]`에 미리 조회해 넣는다. `작성 권한`은 admin 또는 editor 역할이면 성립한다. 일반 규칙은 `권한 후보` 하나이고, 두 역할은 각각 `권한 없음`을 무효로 하는 예외다("또는으로 묶기").

## tangdown:주제
- 이 문서는 `services` 의 `posts` 이다

## tangdown:참조
- `policy` 는 `tangstd/policy` 에서 참조한다
- `state` 는 `tangstd/state` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `관리자` 는 {user: 맥락["current-claim"], user-role: 맥락["current-claim"]["role"], role: "admin"} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다
- `편집자` 는 {user: 맥락["current-claim"], user-role: 맥락["current-claim"]["role"], role: "editor"} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다
- `권한 후보` 는 {value: true} 를 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `권한 없음` 은 {value: false} 를 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `작성자` 는 {user: 맥락["current-claim"], user-id: 맥락["current-claim"]["id"], resource-owner: 맥락["posts"]["author-id"]} 을 기준으로 하는 `policy`.`IsOwner` 쓰는 규칙이다
- `게시글 행 있음` 은 {value: 맥락["posts"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `초안` 은 {from: "draft", current-state: 맥락["posts"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다
- `게시됨` 은 {from: "published", current-state: 맥락["posts"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다
- `제목 없음` 은 {value: 맥락["posts"]["title"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다

## tangdown:사안
- `작성 권한` 의 경우에
  1. `권한 후보` 는 일반 규칙이다
  2. `권한 없음` 은 예외 규칙이다
  3. `관리자` 는 예외 규칙이다
  4. `편집자` 는 예외 규칙이다
  5. `권한 없음` 이면 `권한 후보` 무효다
  6. `관리자` 이면 `권한 없음` 무효다
  7. `편집자` 이면 `권한 없음` 무효다
- `게시 권한` 의 경우에
  1. `posts` 는 필수다
  2. `게시글 행 있음` 은 일반 규칙이다
  3. `권한 없음` 은 예외 규칙이다
  4. `작성자` 는 예외 규칙이다
  5. `작성 가능` 은 `작성 권한` 판정 쓰는 예외 규칙이다
  6. `권한 없음` 이면 `게시글 행 있음` 무효다
  7. `작성자` 이면 `권한 없음` 무효다
  8. `작성 가능` 이면 `권한 없음` 무효다
- `게시글 있음` 의 경우에
  1. `게시글 행 있음` 은 일반 규칙이다
- `draft → published` 의 경우에
  1. `초안` 은 일반 규칙이다
  2. `제목 없음` 은 예외 규칙이다
  3. `제목 없음` 이면 `초안` 무효다
- `published → archived` 의 경우에
  1. `게시됨` 은 일반 규칙이다
```

### services/comment/CommentChecks.md

```markdown ok services/comment/CommentChecks.md
# 댓글 판정

이 폴더의 op 문서들이 같이 쓰는 판정. 행은 op 문서가 `맥락["comments"]`에 미리 조회해 넣는다.

## tangdown:주제
- 이 문서는 `comment` 의 `CommentChecks` 이다

## tangdown:참조
- `policy` 는 `tangstd/policy` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `댓글 행 있음` 은 {value: 맥락["comments"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `댓글 작성자` 는 {user: 맥락["current-claim"], user-id: 맥락["current-claim"]["id"], resource-owner: 맥락["comments"]["author-id"]} 을 기준으로 하는 `policy`.`IsOwner` 쓰는 규칙이다

## tangdown:사안
- `댓글 있음` 의 경우에
  1. `댓글 행 있음` 은 일반 규칙이다
- `댓글 작성자 확인` 의 경우에
  1. `댓글 작성자` 는 일반 규칙이다
```

### services/comment/DeleteComment.md

```markdown ok services/comment/DeleteComment.md
# 댓글 지우기

## tangdown:주제
- 이 문서는 `comment` 의 `DeleteComment` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `지운 행 있음` 은 {value: 맥락["deleted"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안
- `삭제 가능` 의 경우에
  1. `작성자임` 은 `댓글 작성자 확인` 판정 쓰는 일반 규칙이다
- `삭제됨` 의 경우에
  1. `지운 행 있음` 은 일반 규칙이다

## tangdown:업무
- `DeleteComment` 를 한다면
  1. {id: 맥락["request"]["id"]} 로 `모델`.`CommentFindByID` 해서 {result: 맥락["comments"]} 에 쓴다
  2. `댓글 있음` 이 아니면 {code: 404, message: "Comment not found"} 로 `error`.`Response` 한다
  3. `삭제 가능` 이 아니면 {code: 403, message: "Forbidden"} 로 `error`.`Response` 한다
  4. {id: 맥락["comments"]["id"]} 로 `모델`.`CommentDelete` 해서 {result: 맥락["deleted"]} 에 쓴다
  5. `삭제됨` 이 아니면 {code: 404, message: "Comment not found"} 로 `error`.`Response` 한다
```

### services/post/PublishPost.md

```markdown ok services/post/PublishPost.md
# 게시글 게시

조회(404) → 권한(403) → 상태 전이(400 또는 409) → 상태 바꾸기(바뀐 행이 없으면 404) → `post.published` 발행 → 응답. 관문은 자원 사안을 do 조건에서 바로 쓴다(관문 꼴 1). `게시글`.`게시글 있음`은 2에서 이미 판정해 다시 판정하지 않으므로, 바꾼 행은 이 문서의 새 사안 `바뀐 게시글 있음`으로 거절한다(TGMOV-009).

## tangdown:주제
- 이 문서는 `post` 의 `PublishPost` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `큐` 는 `tangstd/queue` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `게시글` 은 `..` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `게시글 행 있음` 은 {value: 맥락["posts"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안
- `바뀐 게시글 있음` 의 경우에
  1. `게시글 행 있음` 은 일반 규칙이다

## tangdown:업무
- `PublishPost` 를 한다면
  1. {id: 맥락["request"]["id"]} 로 `모델`.`PostFindByID` 해서 {result: 맥락["posts"]} 에 쓴다
  2. `게시글`.`게시글 있음` 이 아니면 {code: 404, message: "Post not found"} 로 `error`.`Response` 한다
  3. `게시글`.`게시 권한` 이 아니면 {code: 403, message: "Forbidden"} 로 `error`.`Response` 한다
  4. `게시글`.`draft → published` 이 아니면 {code: 409, message: "Post is not a draft"} 로 `error`.`Response` 한다
  5. {id: 맥락["posts"]["id"], status: "published"} 로 `모델`.`PostUpdateStatus` 해서 {result: 맥락["posts"]} 에 쓴다
  6. `바뀐 게시글 있음` 이 아니면 {code: 404, message: "Post not found"} 로 `error`.`Response` 한다
  7. {topic: "post.published", payload: {post-id: 맥락["posts"]["id"], author-id: 맥락["posts"]["author-id"]}} 로 `큐`.`Publish` 한다
  8. {id: 맥락["posts"]["id"], status: "published"} 로 `response`.`JSON` 한다
```

### services/order/PlaceOrder.md

```markdown ok services/order/PlaceOrder.md
# 주문

입력 검사(400) → 한도(402) → 결제 → 주문 기록 → 응답. "수량이 1보다 작거나 종류가 목록에 없으면 잘못"은 반박 둘이다(하나라도 성립하면 `요청 있음` 무효).

## tangdown:주제
- 이 문서는 `order` 의 `PlaceOrder` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `결제` 는 `internal/payment` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `수량 부족` 은 {value: 맥락["request"]["quantity"], target: 1} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다
- `모르는 종류` 는 {value: 맥락["request"]["kind"], list: ["normal", "gift"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `요청 있음` 은 {value: 맥락["request"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `한도 초과` 는 `current-claim` 그리고 `request` 를 근거로 하는 `결제`.`OverLimit` 쓰는 규칙이다

## tangdown:사안
- `요청 확인` 의 경우에
  1. `요청 있음` 은 일반 규칙이다
  2. `수량 부족` 은 반박 규칙이다
  3. `모르는 종류` 는 반박 규칙이다
  4. `수량 부족` 이면 `요청 있음` 무효다
  5. `모르는 종류` 면 `요청 있음` 무효다
- `한도 확인` 의 경우에
  1. `요청 있음` 은 일반 규칙이다
  2. `한도 초과` 는 반박 규칙이다
  3. `한도 초과` 면 `요청 있음` 무효다

## tangdown:업무
- `PlaceOrder` 를 한다면
  1. `요청 확인` 이 아니면 {code: 400, message: "Invalid order"} 로 `error`.`Response` 한다
  2. `한도 확인` 이 아니면 {code: 402, message: "Over the limit"} 로 `error`.`Response` 한다
  3. 한 번만 {user-id: 맥락["current-claim"]["id"], amount: 맥락["request"]["amount"]} 로 `결제`.`Charge` 해서 {charge-id: 맥락["charge"]} 에 쓴다
  4. {user-id: 맥락["current-claim"]["id"], charge-id: 맥락["charge"], quantity: 맥락["request"]["quantity"]} 로 `모델`.`OrderCreate` 해서 {result: 맥락["orders"]} 에 쓴다
  5. {order: 맥락["orders"]} 로 `response`.`JSON` 한다
```

### services/notify/OnPostPublished.md

```markdown ok services/notify/OnPostPublished.md
# 게시 알림

`post.published`를 받아 작성자에게 메일을 보낸다. 작성자가 없으면 error로 멈춘다(재전달은 큐 런타임이 정한다).

## tangdown:주제
- 이 문서는 `notify` 의 `OnPostPublished` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `메일` 은 `internal/mailer` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `수신자 있음` 은 {value: 맥락["users"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안
- `수신자 확인` 의 경우에
  1. `수신자 있음` 은 일반 규칙이다

## tangdown:업무
- `OnPostPublished` 를 한다면
  1. {id: 맥락["message"]["author-id"]} 로 `모델`.`UserFindByID` 해서 {result: 맥락["users"]} 에 쓴다
  2. `수신자 확인` 이 아니면 {code: 404, message: "Author not found"} 로 `error`.`Response` 한다
  3. {to: 맥락["users"]["email"], post-id: 맥락["message"]["post-id"]} 로 `메일`.`SendPublished` 한다
```

### services/posts.md

```markdown ok-en services/posts.md
# Posts — permission and state transitions

## tangdown:Subject
- this document is `posts` of `services`

## tangdown:See
- see `policy` from `tangstd/policy`
- see `state` from `tangstd/state`
- see `expression` from `tangstd/expression`

## tangdown:Rules
- `admin` uses `policy`.`IsInRole` with {user: ctx["current-claim"], user-role: ctx["current-claim"]["role"], role: "admin"}
- `deny by default` uses `expression`.`IsTrue` with {value: true}
- `author` uses `policy`.`IsOwner` with {user: ctx["current-claim"], user-id: ctx["current-claim"]["id"], resource-owner: ctx["posts"]["author-id"]}
- `post row exists` uses `expression`.`IsNotEmpty` with {value: ctx["posts"]}
- `draft` uses `state`.`IsCurrentState` with {from: "draft", current-state: ctx["posts"]["status"]}
- `no title` uses `expression`.`IsEmpty` with {value: ctx["posts"]["title"]}

## tangdown:Cases
- in case of `can publish`
  1. `posts` is required
  2. `post row exists` is a general rule
  3. `deny by default` is an except rule
  4. `author` is an except rule
  5. `admin` is an except rule
  6. don't `post row exists` when `deny by default`
  7. don't `deny by default` when `author`
  8. don't `deny by default` when `admin`
- in case of `post exists`
  1. `post row exists` is a general rule
- in case of `draft → published`
  1. `draft` is a general rule
  2. `no title` is an except rule
  3. don't `draft` when `no title`
```

### services/post/PublishPost.md

```markdown ok-en services/post/PublishPost.md
# Publish a post

## tangdown:Subject
- this document is `PublishPost` of `post`

## tangdown:See
- see `model` from `yongol/model`
- see `queue` from `tangstd/queue`
- see `error` from `tangstd/errors`
- see `response` from `tangstd/response`
- see `expression` from `tangstd/expression`
- see `posts` from `..`

## tangdown:Rules
- `changed post row` uses `expression`.`IsNotEmpty` with {value: ctx["posts"]}

## tangdown:Cases
- in case of `changed post exists`
  1. `changed post row` is a general rule

## tangdown:Provides
- provides `PublishPost`
  1. do `model`.`PostFindByID` with {id: ctx["request"]["id"]} into {result: ctx["posts"]}
  2. do `error`.`Response` with {code: 404, message: "Post not found"} unless `posts`.`post exists`
  3. do `error`.`Response` with {code: 403, message: "Forbidden"} unless `posts`.`can publish`
  4. do `error`.`Response` with {code: 409, message: "Post is not a draft"} unless `posts`.`draft → published`
  5. do `model`.`PostUpdateStatus` with {id: ctx["posts"]["id"], status: "published"} into {result: ctx["posts"]}
  6. do `error`.`Response` with {code: 404, message: "Post not found"} unless `changed post exists`
  7. do `queue`.`Publish` with {topic: "post.published", payload: {post-id: ctx["posts"]["id"], author-id: ctx["posts"]["author-id"]}}
  8. do `response`.`JSON` with {id: ctx["posts"]["id"], status: "published"}
```
