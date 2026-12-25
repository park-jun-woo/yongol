# features.yaml 문법서

이 문서는 AI가 features.yaml을 처음부터 올바르게 쓰도록 돕는 문법서다. 규칙 목록은 `yongl features codes`, 코드 하나의 설명은 `yongl explain FTV-011`처럼 본다.

## 무엇인가

features.yaml은 yongol에서 사람이 보는 유일한 층이다. 사람은 파일을 열지 않고 GUI로 보고 승인하며, **파일은 AI가 통째로 쓴다**. 그래서 형식이 엄격하다: 모르는 키, 틀린 타입, 중복 키는 모두 파싱 오류(FTP-*)이고, 파싱이 실패하면 검사 규칙은 돌지 않는다.

- 사용자 관점 기능(feature)과 그 기능을 이루는 OpenAPI operation 또는 OpenCLI action(op)을 적는다.
- `backend.controller: opencli`에서는 `path`에 바이너리를 포함한 전체 명령(예: `tool check`)을 쓴다. `op`는 해당 명령의 TANGDOWN 업무와 같아야 한다. 이 경우 HTTP 전용 FTV-002, FTV-004, FTL-005는 적용되지 않는다.
- `backend.controller`가 여러 계약의 목록이면(복합) op마다 `path`의 꼴이 어느 계약인지 정하고, 여러 계약으로 나가는 op는 `path`를 목록으로 쓴다(아래 "복합에서의 path").
- op가 다루는 DB 테이블과 CRUD(`data`)는 **여기에만** 적는다(OpenAPI에는 테이블과 잇는 수단이 없다).
- 테이블의 GUI 표시 이름, 관계(has_many·belongs_to), 상태 전이 구조(states)를 적는다.
- 역할 어휘는 여기에 적지 않는다. manifest.yaml 최상위 `roles:`에서 선언한다(manifest GRAMMAR.md). features에 `roles:`를 적으면 모르는 키(FTP-003)다.

## 파일 위치

| 파일 | 자리 | 누가 쓰나 |
|---|---|---|
| features 카탈로그 | 기본 `<specs>/<app>/features.yaml`, **app마다 하나**. manifest.yaml 최상위 `features:`로 다른 `.yaml` 파일이나 **폴더**를 지정할 수 있다(각 app 폴더 기준 상대 경로, 모든 app에 같은 경로) | AI |
| `.yongol` | `<specs>/<app>/.yongol` (app 폴더마다 하나, 카탈로그가 폴더여도 같은 자리) | 승인 GUI. AI가 직접 쓰지 않는다 |

- 카탈로그는 app 폴더(`yongol/<app>/`)마다 하나다. specs 루트에 `features.yaml`을 두지 않는다.
- 폴더는 짐작해 찾지 않는다. 지정이 없으면 app 폴더의 `features.yaml`만 읽고, 없으면 FTP-001이다. 커져서 나누려면 manifest.yaml에 `features: features/`처럼 적는다.
- **`manifest.yaml`만 예약 이름이다.** 경로가 무엇인지는 이것 하나로 가른다(다른 짐작은 없다):

| 경로 | 뜻 |
|---|---|
| `manifest.yaml`이 있는 폴더 | 명세 폴더. app 폴더마다 아래 app 폴더처럼 |
| 부모에 `manifest.yaml`이 있는 폴더 | app 폴더. manifest `features` 지정(파일·폴더, 아래 규칙 같음)을 따르고, 없으면 `features.yaml` |
| 파일 | features 파일 하나. 이름·위치는 자유, 확장자는 `.yaml`만(`.yml`·`.YAML` 등은 FTP-010) |
| 그 밖의 폴더 | features 폴더(아래 "폴더로 나누기") |

- 검사: `yongl features check <specs>/<app>/features.yaml`, `yongl features check <specs>/<app>`, `yongl features check <features 폴더>`, 또는 `yongl features check <specs>`(app 폴더마다, manifest.yaml의 `features` 지정을 따른다). 승인 잠금 `.yongol`은 카탈로그가 든 app 폴더(위로 올라가 `manifest.yaml`이 있는 가장 가까운 명세 폴더의 바로 아래 폴더)에서만 찾는다(없으면 잠금 대조 없음).

### 폴더로 나누기

폴더를 지정하면 그 아래(하위 폴더 포함) `.yaml` 파일을 모두 읽어 하나로 합친다. 파일마다 이 문서의 최상위 구조(`tables`, `features`)를 그대로 쓴다. **폴더 안의 모든 `.yaml`이 features 문법을 따라야 한다**: 명세 폴더를 잘못 넘기면 그 안의 `sqlc.yaml` 같은 파일이 FTP-003으로 걸린다.

- **순서**: 경로 순(각 폴더 안에서 이름 순, 하위 폴더는 그 이름 자리에). feature는 이 순서로 이어 붙어 GUI에 보인다. 승인 해시는 파일 나눔·이름·순서와 무관하다: 한 파일을 폴더로 쪼개기만 하면 다시 승인할 것이 없다.
- **테이블은 한 곳에만** 정의한다. 두 파일에 같은 테이블 키가 있으면 FTP-005(먼저 나온 파일:줄을 함께 알린다). feature는 다른 파일의 테이블을 `data`·관계로 가리켜도 된다.
- feature id·op가 파일을 넘어 겹치면 FTV-005·FTV-001이 두 위치(다른 파일:줄)를 함께 알린다.
- `.md` 파일(메모, README)은 무시한다. 그 밖의 `.yaml`이 아닌 파일(`.yml`, `.YAML` 대문자 확장자, `.json`, 편집기 백업 포함)은 읽지 않고 FTP-012(check)로 알린다.
- 폴더(하위 폴더 포함) 안에 `manifest.yaml`이 있으면 FTP-011이다. 그 폴더는 명세 폴더이지 features 폴더가 아니다.
- 테이블도 feature도 없는 파일(빈 파일, 주석만)은 FTL-009(lint). 읽을 `.yaml`이 하나도 없으면 FTP-009.

```yaml ok
# features/market.yaml — 판매글 영역
tables:
  posts:
    name: 판매글
features:
  - id: post
    name: 판매글
    desc: 판매글을 올린다
    ops:
      - op: CreatePost
        path: POST /posts
        desc: 판매글을 올린다
        data: {posts: C}
```

## 전체 구조

최상위 키는 `tables`, `features` 둘뿐이다. features가 없거나 비면 FTV-013이다. 테이블을 다루지 않는 op만 있는 프로젝트는 `tables`를 생략해도 된다.

```yaml ok
tables:                            # 키 = DDL 테이블 이름(snake_case)
  users:
    name: 회원                     # 필수, GUI 표시 이름
    has_many: [posts]
  posts:
    name: 판매글
    belongs_to: [users]
    states:                        # 상태 → 다음 상태 목록, 첫 키가 시작 상태
      판매중: [예약중]
      예약중: [판매중, 거래완료]
      거래완료: []                 # 종료 상태는 빈 목록
features:
  - id: account                    # 필수, snake_case, 파일에서 고유
    name: 계정                     # 필수, GUI 표시 이름
    desc: 회원으로 가입하고 로그인한다   # 필수
    ops:                           # 하나 이상
      - op: Register               # 필수, PascalCase operationId, 파일 전체에서 고유
        path: POST /api/v1/register    # 필수, "메서드 경로"
        desc: 회원으로 가입한다     # 필수
        data: {users: C}           # 테이블 키 → CRUD 글자
        public: true               # 선택, 기본 false
  - id: post
    name: 판매글
    desc: 판매자가 물건을 올리고, 구매자가 피드에서 본다
    ops:
      - op: CreatePost
        path: POST /api/v1/posts
        desc: 판매글을 올린다
        data: {posts: C, users: R}
      - op: ListPosts
        path: GET /api/v1/posts
        desc: 판매글 목록을 본다
        data: {posts: R}
        public: true
      - op: ReservePost
        path: "PUT /api/v1/posts/{id}/reserve"
        desc: 판매글을 예약중으로 바꾼다
        data: {posts: RU}
```

## tables

`tables`는 맵이다. 키는 **DDL 테이블 이름**(snake_case, `^[a-z][a-z0-9_]*$`, 어기면 FTV-015)이고 값은 아래 키만 갖는 맵이다.

| 키 | 타입 | 필수 | 뜻 |
|---|---|---|---|
| `name` | 문자열 | 예 | GUI에 보이는 이름. 테이블마다 달라야 한다(FTV-017). 키와 같으면 lint(FTL-004) |
| `has_many` | 문자열 목록 | 아니오 | 자식 테이블(일대다). 대상은 tables에 있어야 한다(FTV-009) |
| `belongs_to` | 문자열 목록 | 아니오 | 부모 테이블(다대일). 대상은 tables에 있어야 한다(FTV-010) |
| `states` | 맵(상태 → 문자열 목록) | 아니오 | 상태 전이 구조. 아래 절 |

- 관계는 **양쪽에** 적는다: A `has_many: [B]`이면 B `belongs_to: [A]`가 반드시 있어야 한다(없으면 FTV-011). 거꾸로 B belongs_to A만 있고 A has_many B가 없으면 lint(FTL-002, 일대일일 수 있다).
- 목록 안에 같은 항목을 두 번 쓰지 않는다(FTV-016).
- 어떤 op의 `data`에도 나오지 않는 테이블은 lint(FTL-003)다. 쓰는 테이블만 적는다.

## states (상태 전이)

상태 열이 있는 테이블에만 쓴다. 꼴은 **맵 `상태: [다음 상태...]`**이다.

- **첫 키가 시작 상태**(새 행이 들어가는 상태)다. 순서에 뜻이 있으므로 시작 상태를 맨 위에 쓴다. `initial:` 같은 별도 키는 없다.
- 값은 그 상태에서 한 번의 전이로 갈 수 있는 상태 목록이다. 종료 상태는 `[]`(값을 비운 `거래완료:`도 같다).
- 다음 상태는 같은 테이블의 상태 키로 선언되어 있어야 한다(FTV-018). 자기 자신을 다음 상태로 적지 않는다(FTV-019).
- 상태가 하나뿐이면 lint(FTL-007), 시작 상태에서 닿지 않는 상태가 있으면 lint(FTL-006).
- 상태 이름은 상태 열에 저장되는 값 그대로 쓴다(한글·영문 모두 된다). 숫자처럼 보이는 값은 따옴표로 감싼다(`"1": ["2"]`, 아니면 FTP-004).
- 전이의 **조건**(누가, 무엇이 참이어야)과 효과는 여기에 적지 않는다. TANGDOWN 프로파일 몫이다. "이 op는 active에서만 된다"를 `active: [active]`로 적지 않는다.

```yaml ok
tables:
  galleries:
    name: 갤러리
    states:
      active: [suspended]          # 순환해도 된다(끝이 없는 수명 주기)
      suspended: [active]
features:
  - id: gallery
    name: 갤러리 관리
    desc: 관리자가 갤러리를 정지하고 되살린다
    ops:
      - op: SuspendGallery
        path: "POST /galleries/{id}/suspend"
        desc: 갤러리를 정지한다
        data: {galleries: RU}
```

## features

`features`는 목록이다. 항목마다 아래 키만 갖는다. 목록 순서는 GUI에 보이는 순서다.

| 키 | 타입 | 필수 | 뜻 |
|---|---|---|---|
| `id` | 문자열 | 예 | snake_case(`^[a-z][a-z0-9_]*$`, FTV-006), 파일에서 고유(FTV-005). 승인 잠금의 열쇠이므로 함부로 바꾸지 않는다 |
| `name` | 문자열 | 예 | GUI 표시 이름. 겹치면 lint(FTL-001) |
| `desc` | 문자열 | 예 | 사람이 읽는 한두 문장 설명 |
| `ops` | 목록 | 예(`topics`가 있으면 아니오) | op 목록. `ops`와 `topics`가 둘 다 없으면 FTV-007 |
| `topics` | 목록 | 아니오 | 이 feature가 구독하는 큐 토픽과 처리기(아래 "publish와 topics") |

빈 문자열(`""`)도 빠진 것과 같다(FTV-008).

## ops

op 하나는 OpenAPI operation 하나다. 키는 아래뿐이다.

| 키 | 타입 | 필수 | 뜻 |
|---|---|---|---|
| `op` | 문자열 | 예 | operationId. PascalCase(`^[A-Z][A-Za-z0-9]*$`, FTV-003), **파일 전체**에서 고유(FTV-001) |
| `path` | 문자열(복합에서는 목록도) | 예 | `"메서드 /경로"`(FTV-004). 메서드+경로는 파일에서 고유(FTV-002, 경로 변수 이름은 무시). 목록은 아래 "복합에서의 path" |
| `desc` | 문자열 | 예 | 이 op가 하는 일 |
| `data` | 맵(테이블 키 → CRUD) | 아니오 | 이 op가 다루는 테이블과 하는 일. 안 다루면 생략 |
| `public` | 불(`true`/`false`) | 아니오 | 인증 없이 부르는 op. 기본 `false` |
| `transaction` | 불, `false`만 | 아니오 | 트랜잭션 예외. 없으면 자동(아래 절) |
| `publish` | 목록 | 아니오 | 이 op가 성공하면 큐에 보내는 메시지(아래 "publish와 topics") |
| `diagnostics` | 목록 | 아니오 | 이 op의 진단과 안내를 표시할 순서로 선언한다 |

### path

- 메서드는 `GET`, `POST`, `PUT`, `PATCH`, `DELETE` 중 하나, **대문자**. 메서드와 경로 사이에 공백 하나.
- 경로는 `/`로 시작한다. 빈 조각(`//`)·`.`·`..` 조각은 안 된다.
- 끝의 `/` 하나는 쓸 수 있고 경로의 일부다. `/front`와 `/front/`는 다른 라우트다(FTV-002에 걸리지 않는다). OpenAPI 경로도 같은 글로 쓴다. `/`와 `/front/`는 그 경로만 받고 `/front/x` 같은 아래 경로는 받지 않는다. 한쪽만 선언하면 생성한 서버는 다른 쪽 요청을 선언한 경로로 돌려보낸다(GET은 301, 그 밖은 307).
- 경로 변수는 조각 전체를 `{식별자}`로 쓴다(`/posts/{id}`). `/posts/{id}.json`, `/posts/:id`는 안 된다. 한 경로에서 같은 변수를 두 번 쓰지 않는다.
- `{`가 들어간 path는 따옴표로 감싸는 편이 안전하다(흐름 맵 `{...}` 안에서는 반드시 감싼다).
- `/posts/{id}`와 `/posts/{postId}`는 같은 라우트다(FTV-002).

#### 복합에서의 path

manifest `backend.controller`가 목록(`[openapi, opencli]` 등)이거나 `asyncapi`일 때, 또는 app에 `RECEIVE` path가 있을 때(바깥 WebSocket 서버의 클라이언트, asyncapi GRAMMAR.md 9절)만 해당한다.

| 꼴 | 계약 | 적용 규칙 |
|---|---|---|
| `메서드 /경로`(대문자 낱말, 공백, `/`로 시작) | OpenAPI operation | FTV-002, FTV-004, FTL-005 |
| `RECEIVE /주소`(채널의 `address`, app의 `route_prefix`는 붙이지 않는다) | AsyncAPI의 `action: receive` 오퍼레이션 | 없음(오퍼레이션과의 대조는 FTAAV-001) |
| 그 밖(명령 전체, 예: `tool post create`) | OpenCLI action | 없음(명령과의 대조는 FTOCV-001) |

```yaml
- {op: ListPosts, path: GET /posts, desc: 목록을 본다}                          # HTTP만
- {op: RebuildIndex, path: tool index rebuild, desc: 색인을 다시 만든다}          # 명령만
- {op: CreatePost, path: [POST /posts, tool post create], desc: 판매글을 올린다}  # 둘 다
- {op: Subscribe, path: RECEIVE /ws, desc: 주제를 구독한다}                      # 메시지만
```

- 이 app이 먼저 보내는 메시지(AsyncAPI의 `action: send`)는 들어오는 입구가 아니므로 op로 적지 않는다.
- `RECEIVE`는 바깥과 주고받는 WebSocket 프레임이다. 아래 `publish`·`topics`는 프로세스 안 큐의 주제다. 둘은 이름이 같아도 이어지지 않는다. 받은 메시지를 큐에 넣거나 큐의 메시지를 내보내려면 업무에 적는다.

- 목록은 서로 다른 계약의 path 둘 이상이다. 계약이 하나인 프로젝트의 목록, 하나짜리 목록, 같은 계약의 path 둘은 FTV-031.
- 목록의 순서는 뜻이 없고 승인 해시에 들어가지 않는다. 문자열로 적은 op의 해시는 목록이 생기기 전과 같다.

### data

키는 `tables`의 키(DDL 이름)이고(없으면 FTV-012), 값은 C·R·U·D 중 하나 이상을 **이 순서로 한 번씩** 쓴 글자열이다(FTV-014).

| 글자 | 뜻 | SQL |
|---|---|---|
| C | 만든다 | INSERT |
| R | 읽는다 | SELECT |
| U | 고친다(상태 바꾸기 포함) | UPDATE |
| D | 지운다 | DELETE |

- 바른 값: `C`, `R`, `CR`, `RU`, `RUD`, `CRUD`. 틀린 값: `UR`(순서), `RR`(중복), `W`(다른 글자), `""`(빈 값: 안 다루면 테이블을 빼라).
- GET op가 C·U·D를 적으면 lint(FTL-005).
- 테이블을 하나도 다루지 않는 op(헬스 체크 등)는 `data`를 생략한다.

```yaml ok
features:
  - id: health
    name: 상태 확인
    desc: 서버가 살아 있는지 본다
    ops:
      - op: Health
        path: GET /health
        desc: 서버 상태를 돌려준다
        public: true
```

### diagnostics

OpenCLI와 OpenAPI 모두 진단을 제공하는 op에만 `diagnostics`를 쓴다. 다음은 op 아래에 들어가는 예다.

```yaml
diagnostics:
  - code: F1
    severity: ERROR
    summary: 한 파일에 함수 하나
    message: "{{.Subject}}에 함수가 여러 개 있습니다."
    languages: {Go: 테스트 파일도 포함}
    explain: 함수를 각각의 파일로 분리한다.
    verification: 선언 개수를 센다.
  - code: G1
    severity: guidance
    summary: 함수 이름은 읽기 쉬운 동사로 정한다.
```

- 항목마다 `code`, `summary`, `severity`가 필요하다. `ERROR`와 `WARNING`은 실행 진단으로 `message`에 Go `text/template` 문법을 쓴다. `guidance`는 문서에만 표시하고 메시지와 판정은 생략한다. 빈 목록과 필수값 누락, 지원하지 않는 심각도, 잘못된 템플릿은 FTV-008이다.
- `languages`는 언어별 설명을 문자열 맵으로, `explain`과 `verification`은 상세 설명과 확인 방법을 문자열로 적는다. 모두 선택 사항이다.
- 같은 op 안에서 번호가 중복되면 FTV-016이다. 진단의 내용과 표시 순서는 승인 해시에 들어간다. 이 목록이 없는 op의 해시는 유지된다.
- `yongl check`는 업무에서 `tangstd/diagnostic`으로 내보내는 판정과 실행 진단을 대조한다(YGV-033). OpenCLI의 종료 코드와 OpenAPI의 HTTP 상태는 각 컨트롤러에서 정한다.

### transaction

트랜잭션은 **자동**이다. op의 일이 쓰기 Model do(INSERT·UPDATE·DELETE 쿼리)를 하나라도 부르면 생성된 백엔드가 트랜잭션을 열고, 쓰기가 없으면 열지 않는다. 그래서 보통은 `transaction`을 적지 않는다.

- 예외만 적는다: `transaction: false`는 쓰기가 있어도 트랜잭션을 열지 않는다(각 Model do가 곧바로 커밋된다).
- `transaction: true`는 자동과 같은 말이라 받지 않는다(FTV-024).
- `false`를 적은 op는 **까닭을 `desc`에 남긴다**. `desc`가 비면 FTV-008이 낸다(까닭이 적혔는지까지는 단독 검사로 알 수 없다).
- 쓰기가 없는 op에 `false`를 적으면 lint(FTL-010). 이 검사는 `data`의 글자만 본다: 어느 테이블에도 C·U·D가 없으면 쓰기가 없다고 본다.
- `publish`가 있고 `data`에 C·U·D가 있는 op는 `false`를 적어야 한다(FTV-030). 생성된 백엔드의 큐는 늘 메모리 큐이고, 트랜잭션 안의 발행은 `queue.ErrTxUnsupported`로 실패해 그 op의 요청이 모두 실패한다.
- `transaction`은 승인할 결정이라 승인 해시에 들어간다(적은 op만. 적지 않은 op의 해시는 이 키가 생기기 전과 같다).

```yaml ok
tables:
  visits:
    name: 방문 기록
features:
  - id: visit
    name: 방문
    desc: 글 방문을 센다
    ops:
      - op: CountVisit
        path: POST /visits
        desc: 방문을 하나 기록한다. 기록 하나만 쓰고 실패해도 되돌릴 것이 없어 트랜잭션 없이 바로 커밋한다
        data: {visits: C}
        transaction: false
```

## publish와 topics (Pub/Sub)

큐 발행과 구독은 TANGDOWN 밖, 여기에 적는다(TANGDOWN의 `tangdown:내부`·`발생 시`는 yongol이 쓰지 않는다, tangdown YGV-010).

- **발행**: op의 `publish`. 항목마다 `topic`(필수)과 `message`(필드 → 타입). op의 TANGDOWN 업무는 `` {topic: "<topic>", payload: {…}} 로 `큐`.`Publish` 한다 ``로 보내고, 그 토픽·`payload` 키가 이 명세와 같아야 한다(tangdown YGV-039).
- **구독**: feature의 `topics`. 항목마다 아래 키.

| 키 | 타입 | 필수 | 뜻 |
|---|---|---|---|
| `topic` | 문자열 | 예 | 구독할 토픽 |
| `handle` | 문자열 | 예 | 처리기 이름 = 처리기 문서 `services/<feature id>/<handle>.md`의 업무 이름. `On` + PascalCase(FTV-025), op 이름·다른 handle과 겹치지 않는다(FTV-026) |
| `message` | 맵(필드 → 타입) | 아니오 | 처리기가 받는 메시지. TANGDOWN은 `맥락["message"]["<필드 kebab>"]`로 읽는다(tangdown YGV-038) |
| `data` | 맵(테이블 키 → CRUD) | 아니오 | op의 `data`와 같다(FTV-012, FTV-014) |
| `transaction` | 불, `false`만 | 아니오 | op의 `transaction`과 같다(FTV-024, FTL-010) |

- `message` 필드 이름은 snake_case, 타입은 지금은 스칼라만: `string`, `int64`, `int32`, `bool`, `uuid`(FTV-027, manifest 클레임과 같은 낱말).
- 같은 토픽의 발행 `message`와 구독 `message`는 필드와 타입이 같아야 한다(FTV-028).
- 발행했는데 구독하는 feature가 없거나, 구독했는데 발행하는 op가 없으면 FTV-029이다. 생성된 백엔드의 큐는 그 백엔드 안에서만 오가므로 어느 한쪽만 있으면 아무도 읽지 않는 메시지이거나 끝내 실행되지 않는 처리기다(레거시 XSS-57).
- 처리기 문서는 op 문서처럼 1:1로 짝짓고(tangdown YGV-033) OpenAPI와는 대조하지 않는다. 처리기의 입력 루트는 `message` 하나이고 응답을 만들지 않는다(tangdown YGV-036·037).
- `publish`와 `topics`는 승인할 결정이라 승인 해시에 들어간다(적은 op·feature만. 적지 않은 것의 해시는 이 키가 생기기 전과 같다).

```yaml ok
tables:
  workflows:
    name: 워크플로
  webhook_deliveries:
    name: 웹훅 전달
features:
  - id: workflow
    name: 워크플로
    desc: 워크플로를 실행한다
    ops:
      - op: ExecuteWorkflow
        path: "POST /workflows/{id}/execute"
        desc: 워크플로를 실행하고 실행됨을 알린다
        data: {workflows: R}
        publish:
          - topic: workflow.executed
            message: {workflow_id: int64, org_id: int64, status: string}
  - id: webhook
    name: 웹훅
    desc: 실행된 워크플로를 웹훅으로 전달한다
    topics:
      - topic: workflow.executed
        handle: OnWorkflowExecuted
        message: {workflow_id: int64, org_id: int64, status: string}
        data: {webhook_deliveries: C}
```

## YAML 쓰기 규칙

- 문서는 하나다. `---`로 둘째 문서를 붙이지 않는다(FTP-006).
- 병합 키 `<<`는 안 된다(FTP-007). 앵커·별칭(`&a`, `*a`)은 값으로 쓸 수 있지만 키를 풀어 쓰는 편이 낫다.
- 같은 맵에 같은 키를 두 번 쓰지 않는다(FTP-005). 같은 상태 이름 두 번도 여기에 든다.
- 모든 키는 문자열이다. `true:`, `1:` 같은 키는 FTP-004다(따옴표로 감싼다).
- 문자열 자리에 수·불을 쓰면 FTP-004다. `name: 2024`는 `name: "2024"`로.
- `public`·`transaction`은 `true`/`false`만 된다. `yes`, `on`, `"true"`는 FTP-004다.
- 흐름 꼴(`{op: X, path: ..., desc: ...}`)과 블록 꼴은 섞어 써도 된다. 주석·공백·따옴표·키 순서는 승인 해시에 들어가지 않는다(단 `states`의 첫 키와 목록 내용은 들어간다).

## 승인 잠금 `.yongol`

`.yongol`은 사람이 GUI에서 feature를 승인한 기록이다. **AI는 이 파일을 직접 쓰거나 고치지 않는다.** features.yaml을 고치면 바뀐 feature는 FTV-020(승인 뒤 바뀜), 새 feature는 FTV-021(미승인), 지운 feature는 FTV-022, 어떤 feature도 쓰지 않는 테이블의 변경은 FTV-023으로 나오고, 사람이 GUI에서 승인하면 사라진다. 이 진단은 오류가 아니라 "승인을 기다린다"는 뜻이다.

형식(참고용, 해시는 정규화한 모델에서 계산한 값이다):

```yaml ok .yongol
hashes:
  features.yaml: sha256:0000000000000000000000000000000000000000000000000000000000000000
features:
  account: sha256:1111111111111111111111111111111111111111111111111111111111111111
  post: sha256:2222222222222222222222222222222222222222222222222222222222222222
```

최상위 키는 `hashes`, `features` 둘뿐이고 features.yaml과 같은 파서·코드(FTP-*)로 읽는다. 해시는 키 순서·주석·흐름 꼴, 그리고 카탈로그를 폴더로 나눈 방식(파일 이름·순서)과 무관하므로 모양만 다듬은 수정이나 파일 나누기는 승인을 깨지 않는다. `hashes`의 키는 카탈로그가 폴더여도 `features.yaml`이다(파일 이름이 아니라 카탈로그 전체 해시라는 뜻).

## 자주 틀리는 것

**옛 `table` 키**: op마다 테이블 하나를 적던 `table:`은 없어졌다. `data`로 테이블별 CRUD를 적는다(어기면 FTP-003).

```yaml
      - op: CreatePost
        path: POST /posts
        desc: 판매글을 올린다
        table: posts                 # 틀림: FTP-003
```

```yaml
        data: {posts: C}             # 바름
```

**옛 `states` 목록 꼴**: 값 목록은 전이가 없어 받지 않는다(FTP-008). 전이는 상태도(state diagram)에서 가져오고, 목록 순서로 추측하지 않는다.

```yaml
    states: [판매중, 예약중, 거래완료]   # 틀림: FTP-008
```

```yaml
    states:                          # 바름
      판매중: [예약중]
      예약중: [판매중, 거래완료]
      거래완료: []
```

**한쪽만 적은 관계**: `users: {has_many: [posts]}`만 쓰고 `posts`에 `belongs_to: [users]`를 빠뜨리면 FTV-011이다. 둘 다 쓴다.

**표시 이름 자리에 테이블 키**: `posts: {name: posts}`는 lint(FTL-004)다. 사람이 읽는 이름(`판매글`)을 쓴다.

**그 밖에**

| 틀림 | 바름 | 코드 |
|---|---|---|
| `path: post /posts` | `path: POST /posts` | FTV-004 |
| `path: GET /posts//` | `path: GET /posts/` | FTV-004 |
| `path: GET /posts/:id` | `path: "GET /posts/{id}"` | FTV-004 |
| `op: create_post` | `op: CreatePost` | FTV-003 |
| `id: PostImage` | `id: post_image` | FTV-006 |
| `data: {posts: UR}` | `data: {posts: RU}` | FTV-014 |
| `tables: {PostImages: ...}` | `tables: {post_images: ...}` | FTV-015 |
| `public: yes` | `public: true` | FTP-004 |
| `active: [active, paused]` | `active: [paused]` | FTV-019 |
| 두 feature에 같은 op | op는 한 feature에만 | FTV-001 |
| `ops: []` 또는 ops 없음(topics도 없음) | op나 구독을 하나 이상 | FTV-007 |
| `handle: WorkflowExecuted` | `handle: OnWorkflowExecuted` | FTV-025 |
| `message: {id: integer}` | `message: {id: int64}` | FTV-027 |
| 발행과 구독의 `message`가 다름 | 같은 필드·타입 | FTV-028 |
| 구독자 없는 `publish`, 발행자 없는 `topics` | 짝을 맞추거나 빼기 | FTV-029 |
| 쓰는 op(`data`에 C·U·D)의 `publish`, `transaction` 없음 | `transaction: false` | FTV-030 |
| `roles:` 키(역할 목록) | manifest.yaml 최상위 `roles:`로 옮기기 | FTP-003 |
| `transaction: true` | `transaction`을 빼기(쓰기가 있으면 자동) | FTV-024 |
