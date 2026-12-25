# features 규칙 목록 (설계 문서)

이 문서는 features 단독 규칙·승인 잠금의 설계 근거다. 진단 코드 목록(요약·레거시 ID·설명·예·고치는 법)의 SSOT는 `codes.yaml`이고(`yongl features codes`, `yongl explain <코드>`로 본다), 코드 상수 `codes_gen.go`는 거기서 `diagnostic.GenerateCodes`로 만든다. 구현(`rules.go`의 규칙 표, 탐지 함수, `Hash`·`VerifyLock`)은 두 문서를 따른다. 쓰는 법은 `GRAMMAR.md`.
교차 규칙(OpenAPI·DDL·SSaC/tangdown·Hurl과 맞대는 것)은 마지막 절에 목록만 있고 구현하지 않았다.

## 무엇인가

features.yaml은 yongol에서 사람이 보는 유일한 층이다. 사람은 파일을 열지 않고 GUI로 보고 승인하며, 파일은 AI가 쓴다. 그래서 형식은 기계에 맞게 엄격하다(주석·순서를 보존해 다시 쓰는 기능은 없다).
prompt → features → OpenAPI·DDL·SSaC로 내려가는 순차 구체화의 첫 계단이고, 다른 SSOT와 일부러 겹치게 둔 복식부기 장부다. OpenAPI에는 DB 테이블과 잇는 수단이 없으므로(`x-` 확장은 쓰지 않는다) op ↔ 테이블 연결(`data`)은 여기에만 있다.

```yaml
tables:                          # 키 = DDL 테이블 이름(GUI에 보이지 않는다)
  posts:
    name: 판매글                 # 필수, GUI 표시 이름
    has_many: [post_images]
    belongs_to: [users]
    states:                      # 상태 → 갈 수 있는 다음 상태, 첫 상태가 시작 상태
      판매중: [예약중]
      예약중: [판매중, 거래완료]
      거래완료: []               # 종료 상태는 빈 목록
features:                        # 사용자 관점 기능, 한 단계
  - id: post                     # 필수, snake_case, 고유(승인 잠금의 열쇠)
    name: 판매글                 # 필수
    desc: 판매자가 물건을 올리고, 구매자가 동네 피드에서 본다   # 필수
    ops:                         # 기계 대조 단위(OpenAPI operation), 하나 이상
      - op: CreatePost           # 필수, PascalCase operationId, 파일 전체에서 고유
        path: POST /api/v1/posts # 필수, "메서드 경로"
        desc: 판매글을 올린다    # 필수
        data: {posts: C, post_images: C}   # 테이블 키 → C R U D 순서 글자, 안 다루면 생략
        public: true             # 선택, 기본 false
```

- 최상위 키는 `tables`, `features` 둘뿐이다(레거시와 같다. 레거시 실제 파일 7개 모두 확인).
- 역할 어휘는 manifest.yaml 최상위 `roles:`에서 선언한다(manifest GRAMMAR.md). 사용자 결정(2026-12-12)으로 features 최상위 `roles`(2026-12-04 도입)를 없앴고, 옛 `roles:`는 전용 진단 없이 모르는 키 FTP-003으로 나온다. 역할 규칙이던 FTV-024~027은 지우고 뒤 코드를 당겼다(아래 "옛 코드 → 새 코드").
- 레거시 op의 `table`(하나)은 `data`(테이블별 CRUD)로 바뀌었다. `public`은 그대로.
- 레거시 `states`(값 목록)는 상태 → 다음 상태 맵으로 바뀌었다(아래 "상태 전이" 절).

## 파일 위치·app

- 카탈로그는 app마다 하나: 기본 `<specs>/<app>/features.yaml`, 또는 manifest.yaml 최상위 `features:`가 가리키는 파일·폴더(각 app 폴더 기준, 모든 app에 같은 경로). specs 루트에는 카탈로그를 두지 않는다. 폴더는 짐작해 찾지 않는다(사용자 결정: 지정 없으면 `features.yaml`, 없으면 FTP-001에 "폴더로 나눴으면 manifest에 지정" 안내). 승인 잠금은 app 폴더마다 `<specs>/<app>/.yongol`(2026-12-12 app 폴더 배치에서 레거시 `<specs>/.yongol`에서 옮김; 자리는 미결로 남긴 임시 결정).
- **경로 판별**(사용자 결정): `manifest.yaml`만 예약 이름이다. `manifest.yaml`이 있는 폴더는 명세 폴더(app 폴더마다), 부모에 `manifest.yaml`이 있는 폴더는 app 폴더(manifest `features` 지정, 없으면 `features.yaml`; `ParseDir`), 파일은 features 파일 하나(이름·위치 자유, 확장자 `.yaml`만, 아니면 FTP-010; `ParsePath`), 그 밖의 폴더는 features 폴더(`ParsePath` → `parseFolder`). 이 판별은 CLI가 하고, `ParsePath`에 넘긴 폴더는 늘 features 폴더라 그 안의 `manifest.yaml`은 FTP-011이다. 명세 폴더를 짐작하는 다른 규칙(예전 CLI의 "features.yaml이 있으면 specs")은 없다.
- **폴더**: 그 아래(하위 폴더 포함) `.yaml`을 `filepath.WalkDir` 순서(폴더마다 이름 순)로 읽어 `Document` 하나로 합친다(`parseFolder`). 위치는 저마다 원래 파일:줄:열을 지킨다(`Source.File`만 폴더). 테이블은 한 곳에만: 두 번째 정의는 FTP-005(첫 정의의 파일:줄)이고 첫 것을 읽는다. feature는 파일 순서대로 이어 붙고(키 경로 `features[i]`는 합친 번호), 파일을 넘는 id·op 중복은 FTV-005·FTV-001이 두 위치를 알린다. 다른 파일의 테이블을 가리키는 것은 허용. 모든 `.yaml`이 features 문법을 따라야 한다(다른 도구의 yaml도 그 문법으로 읽혀 FTP-003 등으로 걸린다). `.md`는 무시, `manifest.yaml`은 읽지 않고 FTP-011, 그 밖의 `.yaml`(소문자 그대로) 아닌 파일(`.yml` 포함)은 FTP-012(check, 예전 lint FTL-008은 은퇴: 수준이 바뀌면 코드도 바뀐다), 테이블·feature가 없는 파일은 FTL-009(lint 유지: 빈 파일·주석만인 파일은 모르는 키·틀린 타입이 없어 features 문법을 어기지 않는다. 아무것도 바꾸지 않을 뿐이라 생성을 막을 까닭이 없다), 읽을 `.yaml`이 없으면 FTP-009. 하위 폴더를 허용하는 까닭: 카탈로그가 커지면 영역별로 묶는다.
- op가 어느 app에 속하는지는 카탈로그가 놓인 app 폴더가 정한다. ft-oa 교차 검사는 그 app의 `api/openapi.yaml`하고만 맞춘다. 레거시 XFO-02처럼 path는 app `route_prefix`나 `servers` 경로가 앞에 붙은 꼴도 같은 라우트로 본다(교차 규칙).

## API

| 이름 | 하는 일 |
|---|---|
| `Parse(path, data)`, `ParseFile(path)` | 파일 하나 엄격 파싱 → `*Document`(Tables, Features, Source) + parse 진단 |
| `ParsePath(path)` | `.yaml` 파일이면 `ParseFile`(다른 확장자는 FTP-010), 폴더면 features 폴더로 안의 `.yaml` 파일을 합친다 |
| `ParseDir(appDir, path)` | manifest `features` 경로(`""`이면 `features.yaml`)를 app 폴더 기준으로 `ParsePath`. 없으면 FTP-001과 안내. manifest를 import하지 않고 경로만 받는다 |
| `Check(doc)` | 단독 규칙(FTV-001~019·024~031, FTL-*) 전부, 위치 순 진단 |
| `Hash(doc) Lock` | 정규화한 모델에서 feature별 해시 + 파일 전체 해시 |
| `VerifyLock(doc, lock)` | 잠금과 견줘 바뀐·미승인·지운 feature, 테이블 변경(FTV-020~023) |
| `ParseLock`, `ParseLockFile`, `MarshalLock` | `.yongol` 읽기(없으면 nil)·쓰기 |
| `SplitPath(path)` | `"POST /x"` → 메서드, 경로 |
| `CodeInfos()` | `codes.yaml`(내장)의 진단 코드 전부(`yongl features codes`, `yongl explain`) |
| `Grammar` | features.yaml 문법서(`GRAMMAR.md` 내장, `yongl features grammar`) |

`Source.Positions`는 키 경로(`tables.posts.states.예약중`, `tables.posts.states.예약중[1]`, `features[0].ops[2].data.posts`)마다 위치를 적는다. 열은 바이트(`diagnostic.ByteCol`).

## 수준·경로

- **check**: 생성을 막는다. **lint**: 권고.
- 파싱 진단(FTP-*)은 모두 check이고, 파싱이 실패하면 규칙은 돌지 않는다. 폴더 파싱의 FTL-009는 parse 단계의 lint다(FTL-008은 은퇴, FTP-012로).
- **모든 단독 규칙은 Go(단순)다.** 면제·우선순위·연쇄 억제가 필요한 규칙이 없다. 연쇄처럼 보이는 것(FTV-011은 대상이 없으면 건너뜀 → FTV-009 몫, FTV-002는 FTV-004가 거부한 경로를 건너뜀, FTV-023은 feature 진단이 있으면 생략)은 모두 if 한 단계로 끝난다. tangine 그래프 후보는 교차 규칙(아래)에만 있다.

## 파싱 진단 (FTP-*)

FTP-001~012(FTP-010 features 파일 확장자, FTP-011 features 폴더 안의 manifest.yaml, FTP-012 features 폴더의 .yaml·.md 아닌 파일). 모르는 키·타입 오류·중복 키·병합 키·둘째 문서는 레거시가 조용히 버리거나 덮어쓰던 것이다. 엄격 파싱으로 하나도 버리지 않는다. 옛 목록 꼴 `states`(FTP-008)는 아래 "상태 전이" 절.

`.yongol`도 같은 파서·코드로 읽는다.

## 단독 규칙 (FTV-001~019·024~033, FTL-*)

FTV-001~019·024~028(check), FTL-001~007·010(lint; FTL-011 은퇴). 폴더 파싱이 내는 FTP-009·011·012와 FTL-009는 규칙 표가 아니라 `parseFolder`가 낸다(위 "파일 위치"). 규칙마다의 요약·레거시 ID·설명은 `codes.yaml`에 있다. 탐지 함수는 `rules.go` 규칙 표에서 코드 상수와 짝짓는다. 레거시에서 바뀐 판정:

- FTV-002: 레거시 FT-02는 경로 문자열을 그대로 비교했다. 이제 경로 변수 이름을 무시한다(`/posts/{id}` = `/posts/{postId}`).
- FTV-003: 레거시 FT-04는 밑줄·소문자 시작을 허용했다. 이제 `^[A-Z][A-Za-z0-9]*$`.
- FTV-004: 레거시 FT-05는 소문자 메서드를 허용하고 경로 변수 꼴을 보지 않았다. 이제 메서드는 GET·POST·PUT·PATCH·DELETE 대문자, `/` 시작, 빈 조각·`.`·`..` 금지(끝의 `/` 하나는 허용하고 다른 라우트로 본다), 경로 변수는 조각 전체 `{식별자}`이고 중복 금지, 그 밖의 조각은 URL 경로 글자만.
- 문(Door)과 방식(Mode): `Document.Mode`는 카탈로그가 아니라 manifest `backend.controller`에서 온다(`yongol.PathMode`). 계약이 하나면 path는 모두 그 계약의 것이고(예전과 같다), 복합이면 꼴로 가른다. 가르는 곳은 `Mode.doorOf` 하나다. `RECEIVE /주소`는 AsyncAPI의 문(`ws`)이고 주소는 여러 op가 함께 쓸 수 있어 중복을 보지 않는다(어느 op의 메시지인지는 AsyncAPI 문서가 정한다). "대문자 낱말 + 공백 + `/`"이면 HTTP로 보므로 모르는 메서드(`FETCH /x`)도 명령이 아니라 FTV-004가 된다. 소문자 메서드(`get /x`)는 명령으로 읽히고 FTOCV-001이 짝 없는 명령으로 잡는다. FTV-002·004·FTL-005는 HTTP path에만 돈다.
- FTV-031: path 목록은 복합에서만, 둘 이상, 계약마다 하나. 목록 하나의 판정(쓸 수 있는 자리인지)과 항목마다의 판정(같은 계약의 두 번째)을 같은 사안으로 한다. 앞의 것이 걸리면 뒤의 것은 보지 않는다. 다른 규칙은 복합이 아닐 때 목록의 첫 path만 읽는다. 목록의 빈 항목은 FTV-008(`path[i]`)이다.
- FTV-011: 레거시 FT-12는 WARN이었다. 일대다는 자식 FK로만 성립하므로 한쪽만 적힌 관계는 모순이라 check로 올렸다. 거꾸로(belongs_to만 있음)는 일대일일 수 있어 lint(FTL-002).
- FTV-012: 레거시 FT-13의 `table`(하나)이 `data`(테이블별 CRUD)로 바뀌었다.
- FTV-016: 같은 상태 키 두 번은 파서가 FTP-005로 잡는다. 이 규칙은 목록 항목만 본다.
- FTV-017: GUI는 표시 이름만 보여 주므로 같은 이름 두 테이블은 사람이 구별할 수 없다(check). feature 이름 중복은 id로 구별되므로 lint(FTL-001).
- FTL-004: 표시 이름이 테이블 키와 같은 것은 변환 초안의 임시 이름이다.

### 트랜잭션 (`transaction`)

사용자 결정(2026-12-05): 생성 백엔드의 트랜잭션은 레거시처럼 자동이다. op의 일이 쓰기 Model do(INSERT·UPDATE·DELETE 쿼리)를 하나라도 부르면 다리가 트랜잭션을 연다(생성기 몫). features는 예외만 적는다.

- **꼴**: op 키 `transaction`, 값은 `false`만. 모델은 `Op.Transaction *bool`: nil(적지 않음, 자동)과 `false`(예외)를 가른다. 파서는 포인터 필드를 null·없음이면 nil로, 아니면 값을 읽어 가리킨다.
- **`true` 금지(FTV-024 check)**: 자동과 같은 말이다. 같은 뜻을 두 꼴로 적지 않는다.
- **쓰기 없는 op의 `false`(FTL-010 lint)**: 단독 검사는 `data` 글자만 본다(어느 테이블에도 C·U·D가 없으면 쓰기 없음). features 안에서 알 수 있는 유일한 근거다. op 구현의 Model do가 실제로 쓰는지는 교차 검사 몫이고 여기서 하지 않는다.
- **까닭은 `desc`에(FTL-011 은퇴)**: 트랜잭션 없이 쓰는 것은 승인할 결정이라 까닭을 op `desc`에 남긴다. 처음에는 `desc`가 비면 lint(FTL-011)를 냈으나 빈 `desc`는 이미 FTV-008이 잡아 중복이라 대체 없이 은퇴했다(`retired: true`, 번호는 다시 쓰지 않는다). 단독 검사로는 까닭이 적혔는지까지 알 수 없다.
- **해시**: `transaction`은 승인할 결정이라 op 정규형에 넣는다. 값이 있을 때만 넣으므로(`omitempty`) 적지 않은 op의 정규형은 바이트까지 그대로이고 기존 잠금이 깨지지 않는다. 그래서 `hashScheme`은 v2 그대로다. `false`를 적으면 그 feature가 FTV-020으로 다시 승인을 받는다.

### 발행·구독 (`publish`, `topics`, E21)

사용자 결정(2026-12-05): Pub/Sub은 TANGDOWN 밖 features.yaml에 적는다. 발행은 op의 `publish`, 구독은 feature의 `topics`(`topic`, `handle`, `message`, `data`, `transaction`). 처리기는 `services/<feature id>/<handle>.md`의 업무 엔드포인트이고 TANGDOWN 발행은 tangstd `queue`.`Publish` do 그대로다(새 `message` 패키지는 없다). 아래 판단은 에이전트 설계다.

- **모델**: `Op.Publish []Publish{Topic, Message}`, `Feature.Topics []Topic{Topic, Handle, Message, Data, Transaction}`. `Message`는 필드 → 타입 맵. 구독만 있는 feature도 승인할 것이 있으므로 FTV-007은 `ops`와 `topics`가 둘 다 없을 때만 낸다.
- **handle 꼴(FTV-025)·유일(FTV-026)**: `On` + PascalCase(사용자 결정). op와 handle은 문서·생성 메서드 이름 공간 하나를 같이 쓰므로 op 이름·다른 handle과 겹치면 check. 빈 handle은 FTV-008.
- **message 타입(FTV-027)**: 지금은 스칼라만(사용자 결정). 낱말은 manifest 클레임 타입에서 목록 타입을 뺀 `string`·`int64`·`int32`·`bool`·`uuid`다. features에는 따로 타입 낱말이 없고 DDL은 dialect 타입이라, 이미 yongol이 쓰는 Go 쪽 낱말을 골랐다.
- **발행·구독 message 대조(FTV-028)**: 같은 토픽이면 필드 이름·타입이 같아야 한다. 발행 쪽 위치에 구독 handle마다 하나씩 낸다.
- **짝 없는 발행·구독(FTV-029 check)**: lint가 아니라 check로 정했다. 생성 백엔드의 큐(memory, 나중의 postgres outbox)는 그 백엔드 안에서만 오가므로 바깥 발행자·구독자가 없다. 구독자 없는 발행은 아무도 읽지 않는 메시지이고 발행자 없는 구독은 끝내 돌지 않는 처리기라 둘 다 카탈로그 실수다. 레거시 XSS-57도 구독 없는 발행을 오류로 냈다. 바깥 시스템과 큐를 나누는 날이 오면 그때 예외 키를 정한다.
- **트랜잭션 안 발행(FTV-030 check)**: `publish`가 있고 `data`에 C·U·D가 있는데 `transaction: false`가 없는 op. 생성 백엔드는 manifest `queue`와 상관없이 늘 `queue.Init(ctx, "memory")`를 쓰고(`pkg/generate/templates/main.go.tmpl`), 메모리 큐는 트랜잭션 안의 발행을 `queue.ErrTxUnsupported`로 거절한다. 레거시 XNS-57(memory 백엔드 + 발행 + 쓰기, WARNING)을 옮겼다. 레거시는 백엔드를 고를 수 있어 경고였지만 지금은 다른 백엔드가 없어 실패가 확정이라 check로 올렸다. 쓰기는 FTL-010처럼 `data` 글자로 본다. 생성기가 postgres 큐(outbox)를 받게 되면 이 규칙의 조건에 manifest `queue.backend`를 더한다.
- **data·transaction**: 처리기도 op와 같은 규칙을 받는다(FTV-012·014·024, FTL-010, FTL-003의 사용 테이블). 검사는 `dataRefs`로 op와 처리기를 함께 펼친다.
- **해시**: `publish`·`topics`는 op·feature 정규형에 넣되 비었으면 뺀다(`omitempty`). 기존 잠금은 바이트까지 그대로이고 `hashScheme`은 v2 그대로다. 발행 목록은 토픽 순, 구독은 handle 순으로 정렬한다(목록 순서는 표시용). 구독 `data`의 테이블 정의도 그 feature 해시에 든다.
- **교차 검사는 tangdown 쪽**: 처리기 문서 1:1(YGV-033), 처리기 맥락(YGV-036·037·038), TANGDOWN 발행 대 `publish` 명세(YGV-039)는 `pkg/tangdown`의 `CheckOps`가 낸다.

### 상태 전이 (`states`)

features는 **전이 구조만** 적는다: 어떤 상태가 있고, 각 상태에서 어느 상태로 갈 수 있는가. 사람은 GUI에서 "거래완료는 예약중에서만 간다"를 보고 승인한다. 전이의 **조건**(누가, 무엇이 참이어야)과 효과는 여기에 없고 yongol용 TANGDOWN 프로파일이 맡는다(TANGDOWN이 권한·상태 전이를 책임지고 Mermaid stateDiagram SSOT는 없어지는 방향).

- **꼴**: 맵 `상태: [다음 상태...]`. 종료 상태는 `[]`(또는 값 없이 `거래완료:` = null, 같은 뜻). 상태가 없는 테이블은 `states`를 생략한다(`states: {}`도 같다).
- **모델**: `Table.States []State{Name, Next}`, 적힌 순서 그대로. Go 맵으로 받지 않는 까닭: (1) 시작 상태를 첫 키로 표시하므로 순서가 뜻을 갖는다, (2) GUI는 상태를 적힌 순서(사람이 읽는 흐름 순)로 보여 준다. 파서는 yaml.Node를 직접 걸으므로 YAML 맵의 키 순서를 믿을 수 있다.
- **시작 상태 = 첫 키**: "들어오는 전이가 없는 상태"로는 판별할 수 없다. 사양 예시부터 판매중 ← 예약중(예약 취소)으로 시작 상태에 들어오는 전이가 있고, communy galleries(active ↔ suspended)처럼 모든 상태가 순환에 있는 테이블도 있다. 따로 표시(`initial:` 키 등)를 두면 맵 안에 상태가 아닌 키가 섞이므로 가장 작은 꼴인 "첫 키"를 택했다. 레거시 stateDiagram 9개는 모두 `[*] -->`가 하나였다(시작 상태가 여럿인 테이블은 없다).
- **자기 전이 금지(FTV-019 check)**: 레거시 stateDiagram의 `active --> active: ExecuteWorkflow`는 상태를 바꾸지 않고 "이 op는 active에서만 된다"는 조건을 그림에 끼운 것이다. 조건은 TANGDOWN 몫이고, features에 남기면 사람에게 아무것도 바꾸지 않는 고리를 승인하게 한다.
- **닿지 않는 상태(FTL-006)는 lint**: 다른 곳에서 옮겨 온 행만 갖는 상태가 있을 수 있고, 다이어그램이 없는 변환 초안(모든 목록이 빈 것)도 파싱·check를 통과해야 한다.
- **채택하지 않은 검사**: "빠져나갈 수 없는 비종료 상태"는 이 꼴에서 생기지 않는다(다음 목록이 빈 상태가 곧 종료 상태다). "종료 상태에 닿지 못하는 순환"은 galleries(active ↔ suspended)처럼 끝이 없는 수명 주기가 정상이므로 규칙으로 두지 않는다.
- **옛 목록 꼴은 받지 않는다(FTP-008)**: 목록에는 전이가 없어 승인할 구조가 없고, 레거시 features.yaml은 어차피 변환(표시 이름·feature 묶음·data)을 거쳐야 하므로 호환 읽기는 두지 않는다. 변환은 같은 테이블의 stateDiagram에서 전이를 가져오고, 목록 순서로 전이를 추정하지 않는다.
- 연쇄는 if 한 단계다: FTV-018은 빈 항목(FTV-008 몫)을, FTV-019·FTL-006은 이름이 빈 상태를 건너뛴다. FTL-006은 선언되지 않은 대상(FTV-018 몫)을 따라가도 결과가 같다.

### 레거시 규칙 처분

| 레거시 | 처분 | 까닭 |
|---|---|---|
| Load 필수 op/path/desc | FTV-008로 | 파서는 구조만, 값 필수는 규칙에서 |
| FT-01, 02, 04, 05, 10, 11, 13, 14 | 이어받음(02·04·05는 강화) | |
| FT-12 WARN | check로 올림 | 위 "단독 규칙" 절 |
| FT-03 해시 불일치 | FTV-020~023으로 바꿈 | 파일 바이트 해시 → 정규화 모델 해시, 파일 하나 → feature 단위 |
| FT-16 tables 필수 | 버림 | data를 안 쓰는 op만 있는 파일(레거시 zenflow/sonnet4_6)도 맞다. 쓰는 테이블이 없으면 FTV-012가 잡는다 |
| FT-17 op마다 table 필수 | 버림 | 사양: 데이터를 안 다루는 op는 data 생략(Health 등) |
| INI-01 `.yongol` 없으면 WARN | 버림 | features가 있는데 잠금이 없으면 모든 feature가 FTV-021이다. 프로젝트 초기화 여부는 features의 관심사가 아니다 |
| featcheck(빈 features면 오류, 필수 필드) | Check로 | `yongol hash`·`features add/remove`가 쓰던 검사와 같은 규칙 표 |
| `features add/remove`의 주석·순서 보존 쓰기 | 버림 | 파일은 AI가 통째로 쓰고 GUI는 보기·승인 전용 |

## 승인 잠금 (`.yongol`, FTV-020~023)

```yaml
hashes:
  features.yaml: sha256:<파일 전체>
features:
  account: sha256:<feature 하나>
  post: sha256:<feature 하나>
```

- **정규화**: 해시는 파일 바이트가 아니라 파싱한 모델에서 계산한다. 정규형은 `yongol-features/v2\n` 뒤에 붙인 JSON(구조체 필드 순서 고정, 맵 키 정렬)의 SHA-256이다. 키 순서·공백·따옴표·흐름/블록 꼴·주석은 해시에 들어가지 않는다. feature·op의 목록 순서(보여 주는 순서), has_many·belongs_to·다음 상태 목록의 순서(집합)도 들어가지 않는다. 상태는 `initial`(첫 상태) + `states`(상태 → 정렬한 다음 상태) 꼴로 들어간다: 시작 상태가 바뀌면 해시가 바뀌고, 그 밖의 상태 순서(GUI 표시 순서)는 들어가지 않는다. 종료 상태의 `[]`와 null은 같다. 빠진 `data`와 `data: {}`, 빠진 `states`와 `states: {}`도 같다. 정규화가 바뀌면 `hashScheme`을 올린다(시험이 고정 해시로 지킨다).
- **v1 → v2**: `states`가 값 목록에서 전이 맵으로 바뀌어 정규형이 달라졌다. 상태가 없는 테이블만 쓰는 feature는 v1 정규형과 JSON이 같지만, 접두어를 올려 v1 잠금은 모두 FTV-020으로 나온다(형식이 바뀐 파일을 한 번 다시 승인한다; 새 형식 잠금은 아직 쓰인 곳이 없다).
- **feature 해시**: id·name·desc, op마다 op·path·desc·data·public·transaction(적었을 때만, op 순 정렬), 그리고 그 feature의 op data가 가리키는 **테이블 정의**(키·표시 이름·관계·시작 상태·전이). GUI에서 feature를 승인하는 사람은 그 feature의 CRUD 아이콘과 테이블 표시 이름을 보고 승인하므로, 그 테이블의 이름·관계·전이가 바뀌면 그 테이블을 쓰는 feature만 다시 승인해야 한다.
- **폴더 불변**: 정규형은 합친 모델(feature id → 해시 맵, 키로 정렬한 테이블)이라 카탈로그를 폴더로 나눈 방식(파일 이름·순서·하위 폴더·확장자)이 해시에 들어가지 않는다. 그래서 정규형은 그대로이고 `hashScheme`은 v2를 유지한다(`TestHashSplit`: 예시 한 파일과 그것을 두 파일로 나눈 폴더의 잠금이 같다). `hashes`의 키는 폴더여도 `features.yaml`.
- **파일 전체 해시**: 모든 테이블 정의(쓰이지 않는 것 포함) + feature id → feature 해시. 어떤 feature도 쓰지 않는 테이블의 변경은 전체 해시에만 나타난다.
- **역할을 뺀 뒤(2026-12-12)**: 정규형의 `roles`는 비면 생략(`omitempty`)이었으므로, `roles: []`로 승인한 잠금은 키를 빼도 해시가 바이트까지 같다(`TestDigest` 고정 값 그대로, `hashScheme` v2 유지). 역할을 선언한 채 승인한 잠금은 전체 해시가 달라져 FTV-023 하나로 다시 승인을 받는다(feature 해시는 그대로).
- **잠금 파일**: 이름·최상위 `hashes` 키는 레거시 그대로, 자리는 app 폴더(`<specs>/<app>/.yongol`, 레거시는 `<specs>/.yongol`). 바뀐 점: `hashes.features.yaml` 값이 바이트 해시에서 정규화 모델 해시로 바뀌고, `features:`(id → 해시)가 더해진다. 레거시 잠금은 `features`가 없으므로 모든 feature가 FTV-021(미승인)로 나온다: 새 형식으로 바꾼 뒤 한 번 다시 승인한다.

진단 위치: FTV-020·021은 그 feature, FTV-022는 `features` 키, FTV-023은 `tables` 키. FTV-023은 feature 진단(020~022)이 하나도 없을 때만 낸다(그때 전체 해시 차이는 어떤 feature도 쓰지 않는 테이블의 변경이다).

`VerifyLock`은 잠금 파일을 쓰지 않는다. 승인(GUI)이 `Hash`로 새 잠금을 만들어 `MarshalLock`으로 쓴다. 부분 승인(feature 하나만)은 옛 잠금의 `Features[id]`만 새 값으로 바꾸고 전체 해시는 모든 feature가 승인된 뒤에 바꾸면 된다(호출하는 쪽 몫).

## 옛 코드 → 새 코드

2026-12-04 진단 코드를 `<SSOT 두 글자><P|V|L>-<세 자리>` 꼴로 통일했다(P 파싱·V 검증 = check, L 린트 = lint). 번호는 옛 순서(파싱 상수 순, 규칙 표 순)를 지켜 글자마다 001부터 빈칸 없이 매겼다. 잠금 코드(옛 FT-L*)는 수준이 check이므로 V이고, 단독 check 규칙 뒤에 이어 붙였다. 은퇴한 FT-03·FT-16·FT-17은 번호를 받지 않았다. 코드마다의 옛 코드(직전 FT-P01·FT-06·FT-L01 등과 yongol 이전 레거시 ID)는 `codes.yaml`의 `legacy`에 있다.

2026-12-12 역할을 manifest로 옮기며 역할 전용 코드 FTV-024(roles 키 없음)·025(역할 id 꼴)·026(역할 중복)·027(예약 역할, 은퇴)을 지우고 뒤 코드를 빈칸 없이 당겼다: 028→024(`transaction: true`), 029→025(handle 꼴), 030→026(handle 유일), 031→027(message 타입), 032→028(message 대조), 033→029(짝 없는 발행·구독). 역할을 함께 다루던 FTV-008·FTV-023·FTL-009는 번호를 지키고 역할 부분만 뺐다.

## 교차 규칙 (구현하지 않음)

| 새 규칙(안) | 대조 | 수준 | 레거시 | 경로 |
|---|---|---|---|---|
| op ⊆ OpenAPI | features op마다 같은 operationId가 그 app의 OpenAPI에 있다 | check | XFO-01 | Go |
| OpenAPI ⊆ op | OpenAPI operationId마다 features op가 있다 | check | XOF-01 | Go |
| path = OpenAPI 라우트 | op의 메서드·경로가 그 operation의 메서드·경로와 같다(변수 이름 무시, app `route_prefix`·`servers` 경로 접두사 허용) | check | XFO-02 | 그래프 후보(접두사 허용은 면제) |
| public ↔ security | `public: true` ↔ operation `security: []`(또는 전역 security 없음) | check | 없음(레거시는 init 스캐폴드·rego에서만 씀) | Go |
| tables ⊆ DDL | tables 키마다 DDL 테이블이 있다 | check | XFD-01 | Go. 구현: FTPGV-001(`pkg/ft-pg`) |
| belongs_to ↔ FK | B belongs_to A이면 B의 DDL에 A로 가는 FK(REFERENCES)가 있다. 이름 관례(`<단수>_id` 열)는 증거로 보지 않는다 | check | XFD-02 | Go. 구현: FTPGV-002(`pkg/ft-pg`) |
| FK → 관계 | DDL FK가 있는데 features에 관계가 없다 | lint | 없음 | Go |
| 전이 = TANGDOWN 전이 | features 테이블마다 (상태, 다음 상태) 집합이 TANGDOWN 프로파일이 그 테이블에 선언한 전이 집합과 같다(시작 상태도 같다). features는 구조, TANGDOWN은 조건·효과 | check | XFS-01(states ⊆ stateDiagram 상태) → 전이 집합 동일로 강화, stateDiagram 대신 TANGDOWN | Go |
| 상태 집합 = DDL | features 상태 이름 집합이 그 테이블 상태 열의 DDL `CHECK (status IN (...))` 또는 enum 값 집합과 같다. 시작 상태가 열 DEFAULT와 같다 | check | 없음(시작 상태 = DEFAULT는 XDM-28) | 그래프 후보(상태 열 찾기: 열 이름 관례 `status`·`state` 면제, CHECK·enum 둘 중 하나). 구현: 시작 상태 = DEFAULT만 FTPGV-003(`pkg/ft-pg`, 상태 열은 상태를 모두 담는 enum CHECK 열 하나, 없으면 DEFAULT가 상태 이름인 열 하나; 못 정하면 판정 안 함). 집합 동일은 아직 |
| 실제 전이 ⊆ 선언 | 구현(TANGDOWN/sqlc)의 `UPDATE ... SET status = 'B' WHERE ... status = 'A'`(또는 TANGDOWN 전이 동작)가 만드는 (A, B)가 features 전이에 있다. 이전 상태를 알 수 없는 UPDATE(WHERE에 상태 조건이 없음)는 B가 어느 상태의 다음 상태로 선언됐는지만 본다 | check | 없음 | 그래프(이전 상태를 모르는 경우의 완화가 예외) |
| data 실제 ⊆ 선언 | op 구현(SSaC/tangdown)의 Model 호출·sqlc 쿼리 문장 종류가 data에 선언된 글자 안에 있다 | check | 없음 | 그래프(아래 예외) |
| data 선언 ⊆ 실제 | data에 선언한 글자마다 그 테이블에 그 종류의 호출·문장이 있다 | check | 없음 | 그래프(아래 예외) |

### CRUD 대조

| 글자 | sqlc 문장(`schema.Query.Stmt.Kind`, `With[*].Stmt.Kind`) | SSaC/tangdown |
|---|---|---|
| C | `insert` | `@post` |
| R | `select` | `@get` |
| U | `update` | `@put`, `@state` |
| D | `delete` | `@delete` |

예외(그래프 후보: 규칙이 아니라 반박을 꺾는 조건이라 여러 대조 규칙이 공유한다):

- **소프트 삭제**: `UPDATE ... SET deleted_at = ...`(DDL에서 표시한 열)는 D로 인정한다. U로도 볼지는 정해야 한다.
- **upsert**: `INSERT ... ON CONFLICT DO UPDATE`는 C+U, `ON CONFLICT DO NOTHING`은 C.
- **RETURNING / 하위 SELECT**: `INSERT ... SELECT`·`UPDATE ... FROM`의 읽기 대상(From)은 R로 셀지 정해야 한다.
- **데이터 변경 CTE**: `WITH x AS (DELETE ...)`는 With 멤버의 문장 종류도 센다.

### `pkg/schema`로 대조할 수 있는가

- 된다: `Query.Stmt.Kind`(select/insert/update/delete)와 `Stmt.Target`(INSERT INTO·UPDATE·DELETE FROM 대상), `Stmt.From`(읽기 대상), `With[*].Stmt`(데이터 변경 CTE)로 쿼리마다 (테이블, 글자) 집합을 만들 수 있다. 쿼리 → op 연결은 SSaC/tangdown의 Model 호출(sqlc 쿼리 이름)로 한다.
- 모자란 것 1: `QueryStmt`에 ON CONFLICT 정보가 없다. upsert 예외를 쓰려면 `OnConflict`(""/"nothing"/"update") 같은 필드가 필요하다(지금은 `Query.SQL` 원문을 다시 봐야 한다).
- 모자란 것 2: `QueryStmt`에 UPDATE의 SET 열 목록이 없다. 소프트 삭제(어느 열을 바꾸는지)를 알려면 `Set []string`이 필요하다.
- 모자란 것 3: 소프트 삭제 열 표시. 사양은 DDL `@archived`를 말하지만 레거시·`pkg/postgres`의 `@archived`(`Table.Archived`, `Column.Archived`)는 "은퇴한 테이블·열" 뜻이다. 같은 표시를 두 뜻으로 쓸지, `@soft_delete` 같은 표시를 새로 둘지 정해야 한다.
