# Hurl 시험 문법서

yongol의 HTTP 시험은 표준 [Hurl](https://hurl.dev) 6.0.0 파일이다. yongol은 Hurl 위에 DSL을 더하지 않는다. 이 패키지 파서는 hurl_core 6.0.0 파서를 Go로 옮긴 것이어서, 여기서 통과한 파일은 `hurl`도 같은 뜻으로 읽는다. 검사: `yongl hurl check <tests 폴더 또는 .hurl 파일>`.

## 1. 파일 위치와 이름

```
yongol/
└── tests/
    ├── smoke.hurl            # 모든 op를 한 번씩 부르는 기본 시험. 하나만
    ├── scenario-<이름>.hurl   # 여러 op에 걸친 업무 흐름 (가입 → 로그인 → 주문 → 결제)
    ├── invariant-<이름>.hurl  # 상태가 바뀐 뒤에도 지켜져야 할 불변식
    └── <묶음>/*.hurl          # 하위 폴더도 모두 읽는다
```

- 확장자는 `.hurl`(대소문자 무시). 폴더를 주면 하위 폴더까지 `.hurl` 파일을 경로 이름 순으로 모두 읽는다.
- 파일은 UTF-8(BOM 허용). 아니면 `HUP-001`.
- `tests/` 폴더가 있는데 `.hurl` 파일이 하나도 없으면 `HUL-001`(lint). 시험을 쓰지 않을 app은 `tests/` 폴더를 두지 않는다.
- 파일마다 따로 실행된다. 한 파일에서 잡은 변수(`[Captures]`)는 다른 파일에서 쓸 수 없다. 로그인은 파일마다 다시 한다.
- 실행: `hurl --test --variable host=http://localhost:8080 --glob 'tests/**/*.hurl'`. 서버 주소는 늘 변수 `{{host}}`로 쓴다.

## 2. 전체 구조

파일은 **항목(entry)**의 나열이다. 항목 하나 = 요청 하나 + (선택) 응답 하나. 항목 사이에는 빈 줄이나 주석 줄을 둘 수 있다.

```
# 주석 (op 이름을 적는 관례)
METHOD URL                 ← 요청 줄
Header-Name: value         ← 요청 헤더 (0개 이상)
[Section]                  ← 요청 섹션 (0개 이상)
...
본문                        ← 요청 본문 (선택, 맨 끝)
HTTP 200                   ← 응답 줄 (선택)
Header-Name: value         ← 응답 헤더 단정 (0개 이상)
[Captures]                 ← 응답 섹션: Captures, Asserts
...
본문                        ← 응답 본문 단정 (선택, 맨 끝)
```

순서는 고정이다: 요청 줄 → 헤더 → 섹션 → 본문 → 응답 줄 → 헤더 → 섹션 → 본문. 순서를 어기거나 문법에 맞지 않으면 그 파일은 항목 없이 `HUP-002` 하나만 낸다(Hurl처럼 첫 오류에서 멈춘다).

## 3. yongol에서 쓰는 꼴

### 3.1 기본 예 (Bearer 인증)

```hurl ok tests/smoke.hurl
# Login
POST {{host}}/auth/login
Content-Type: application/json
{
  "email": "admin@example.com",
  "password": "p@ssw0rd!"
}
HTTP 200
[Captures]
token: jsonpath "$.access_token"

# CreateWorkflow
POST {{host}}/workflows
Content-Type: application/json
Authorization: Bearer {{token}}
{
  "title": "Smoke Test Workflow",
  "trigger_event": "on_signup"
}
HTTP 201
[Captures]
wf_id: jsonpath "$.workflow.id"
[Asserts]
jsonpath "$.workflow.title" == "Smoke Test Workflow"
jsonpath "$.workflow.status" == "draft"

# ListWorkflows
GET {{host}}/workflows
Authorization: Bearer {{token}}
HTTP 200
[Asserts]
jsonpath "$.workflows" count >= 1

# GetWorkflow
GET {{host}}/workflows/{{wf_id}}
Authorization: Bearer {{token}}
HTTP 200
[Asserts]
jsonpath "$.workflow.id" == {{wf_id}}
```

### 3.2 쿠키 + CSRF 인증

안전한 요청(GET)에서 CSRF 쿠키를 잡고, 상태를 바꾸는 요청마다 같은 값을 헤더로 보낸다(double-submit).

```hurl ok tests/scenario-signup.hurl
GET {{host}}/api/workflows
HTTP 200
[Captures]
csrf: cookie "XSRF-TOKEN"

# Register
POST {{host}}/auth/register
Content-Type: application/json
X-XSRF-TOKEN: {{csrf}}
{ "email": "smoke+{{newUuid}}@example.com", "password": "p@ssw0rd!" }
HTTP 201
[Asserts]
jsonpath "$.user.id" isInteger
```

### 3.3 오류 응답 시험

상태 코드만 확인해도 된다. 응답 줄 뒤에 섹션이 없어도 된다.

```hurl ok tests/scenario-conflict.hurl
# ActivateWorkflow — 409 already active
POST {{host}}/workflows/{{wf_id}}/activate
Authorization: Bearer {{token}}
HTTP 409

# GetWorkflow — 404
GET {{host}}/workflows/999999
Authorization: Bearer {{token}}
HTTP 404
[Asserts]
jsonpath "$.error" exists
```

### 3.4 요청 줄

- `METHOD URL`. 메서드는 **대문자 ASCII 글자**(`GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `CONNECT`, `OPTIONS`, `TRACE`, `PATCH`, 그 밖의 대문자 낱말도 허용). 메서드와 URL 사이에 공백 하나 이상.
- URL은 줄 끝(또는 `#` 주석)까지. 자기 API는 `{{host}}/경로`로 시작한다. 경로 매개변수는 잡아 둔 변수로 채운다(`{{host}}/users/{{user_id}}`).
- 줄 앞 공백은 허용된다.

### 3.5 헤더

- `이름: 값` 한 줄에 하나. 이름은 글자·숫자와 `_ - . [ ] @ $`(그 밖의 글자는 `\` 이스케이프). `:` 앞뒤 공백 허용.
- 값은 줄 끝까지(뒤 공백 제외). **`#`부터는 주석**이고, 탭이나 제어 문자에서도 값이 끝난다. 값에 `#`이 필요하면 `\#`.
- 응답 줄 뒤의 헤더는 "그 헤더가 이 값이어야 한다"는 단정이다.

### 3.6 응답 줄

- `HTTP <상태>`. 버전은 `HTTP`, `HTTP/1.0`, `HTTP/1.1`, `HTTP/2`, `HTTP/3`, `HTTP/*` 중 하나. 상태는 숫자 또는 `*`(아무 상태). `HTTP 200 OK`처럼 뒤에 글을 붙이지 않는다.

### 3.7 [Captures]

`변수이름: 질의 [필터...]`. 응답에서 값을 뽑아 이 파일의 뒤 요청에서 `{{변수이름}}`으로 쓴다.

```hurl ok tests/scenario-captures.hurl
POST {{host}}/orders
Content-Type: application/json
Authorization: Bearer {{token}}
{ "item_id": {{item_id}}, "qty": 2 }
HTTP 201
[Captures]
order_id: jsonpath "$.order.id"
first_line: jsonpath "$.order.lines" nth 0
location: header "Location"
session: cookie "SESSION"
order_status: jsonpath "$.order.status"

GET {{location}}
Cookie: SESSION={{session}}
HTTP 200
[Asserts]
jsonpath "$.order.id" == {{order_id}}
jsonpath "$.order.lines[0]" == {{first_line}}
jsonpath "$.order.status" == "{{order_status}}"
```

캡처한 변수는 같은 파일 뒤 요청이나 같은 응답의 `[Asserts]`에서 읽어야 한다. 아무 데서도 읽지 않는 캡처는 `HUL-002`(lint).

캡처 이름은 나중에 `{{...}}`로 부를 것이므로 **글자·숫자·`_`·`-`만** 쓴다(`order.id` 같은 점 이름은 `{{order.id}}`로 부를 수 없다).

### 3.8 [Asserts]

`질의 [필터...] 술어`. 줄마다 단정 하나.

```hurl ok tests/invariant-balance.hurl
GET {{host}}/accounts/{{account_id}}
Authorization: Bearer {{token}}
HTTP 200
[Asserts]
status == 200
header "Content-Type" contains "application/json"
jsonpath "$.account.id" == {{account_id}}
jsonpath "$.account.balance" >= 0
jsonpath "$.account.name" != null
jsonpath "$.account.closed" == false
jsonpath "$.account.tags" count == 2
jsonpath "$.account.email" matches /^[^@]+@[^@]+$/
jsonpath "$.account.created_at" isIsoDate
jsonpath "$.account.deleted_at" not exists
jsonpath "$.account.items[0].sku" startsWith "SKU-"
body contains "balance"
duration < 1000
```

- **질의(query)**: `status`, `url`, `header "이름"`, `cookie "이름"`(속성은 `cookie "이름[Max-Age]"`, 속성: `Value Expires Max-Age Domain Path Secure HttpOnly SameSite`), `body`, `jsonpath "식"`, `xpath "식"`, `regex "식"` 또는 `regex /식/`, `variable "이름"`, `duration`, `bytes`, `sha256`, `md5`, `certificate "Subject"`(`Subject Issuer Start-Date Expire-Date Serial-Number`).
- 질의 인자는 **큰따옴표 문자열**이다. `jsonpath $.id`처럼 따옴표를 빼면 `HUP-002`.
- **필터**(질의 뒤에 공백으로 이어 씀, 여러 개 가능): `count`, `nth <n>`, `jsonpath "식"`, `xpath "식"`, `regex "식"`, `replace "식" "새값"`, `split ","`, `toInt`, `toFloat`, `toDate "형식"`, `format "형식"`, `decode "문자셋"`, `daysAfterNow`, `daysBeforeNow`, `htmlEscape`, `htmlUnescape`, `urlEncode`, `urlDecode`.
- **술어(predicate)**: 앞에 `not `을 붙여 뒤집을 수 있다.
  - 값을 받는 것: `==` `!=` `>` `>=` `<` `<=`(낱말로 `equals` `notEquals` `greaterThan` `greaterThanOrEquals` `lessThan` `lessThanOrEquals`도 됨), `startsWith`, `endsWith`, `contains`, `includes`, `matches`.
  - 값이 없는 것: `exists`, `isEmpty`, `isInteger`, `isFloat`, `isNumber`, `isBoolean`, `isString`, `isCollection`, `isDate`, `isIsoDate`.
  - 크기 비교(`>` 등)는 정수·실수·문자열·`{{변수}}`만, `startsWith`·`endsWith`·`contains`는 문자열·`hex,...;`·`base64,...;`만, `matches`는 문자열·`/정규식/`만 받는다.
- **술어 값**: `null`, `true`, `false`, 정수, 실수, `"문자열"`, `{{변수}}`, `/정규식/`(Go regexp로 컴파일돼야 함), `` `한 줄 문자열` ``, 여러 줄 문자열, `hex,0A1B;`, `base64,SGVsbG8=;`, `file,경로;`.

### 3.9 변수 `{{...}}`

- `{{이름}}` — 이름은 글자·숫자·`_`·`-`. 괄호 안 앞뒤 공백은 허용(`{{ token }}`).
- 함수 둘: `{{newUuid}}`(새 UUID), `{{newDate}}`(현재 시각).
- 쓸 수 있는 곳: URL, 헤더 값, 섹션 값, JSON 본문의 문자열 안(`"smoke+{{newUuid}}@x.com"`)이나 값 자리(`"id": {{wf_id}}`), 술어 값, 파일 이름.
- 값은 `--variable host=...` 같은 실행 인자, `[Captures]`, `[Options]`의 `variable:`에서 온다.

### 3.10 요청 본문

헤더·섹션 다음, 응답 줄 앞에 둔다. 빈 줄을 사이에 두어도 된다.

- JSON: `{ ... }`, `[ ... ]`(엄격한 JSON. 끝 쉼표 금지. 값 자리에 `{{변수}}` 허용).
- XML: `<root>...</root>`.
- 여러 줄 문자열: ```` ``` ````로 열고 닫는다. 여는 줄에 언어(`json`, `xml`, `graphql`)와 속성(`escape`, `novariable`, 쉼표로 구분)을 둘 수 있다.
- 한 줄 문자열 `` `...` ``, `base64,...;`, `hex,...;`, `file,경로;`.

````hurl ok tests/scenario-bodies.hurl
POST {{host}}/notes
Content-Type: text/plain
Authorization: Bearer {{token}}
```
first line
second line
```
HTTP 201

POST {{host}}/graphql
```graphql
{ me { id } }
```
HTTP 200
````

응답 본문(응답 섹션 뒤)은 "응답 본문 전체가 이것과 같아야 한다"는 단정이다. 일부 필드만 확인하려면 본문 대신 `[Asserts]`의 `jsonpath`를 쓴다.

### 3.11 주석과 줄

- `#`부터 줄 끝까지 주석. 줄 맨 앞이나 값 뒤에 둘 수 있다. 관례상 요청 앞에 `# OperationId — 설명` 한 줄을 둔다.
- 줄바꿈은 `\n` 또는 `\r\n`. 공백은 스페이스와 탭.

## 4. 그 밖에 Hurl 6.0.0이 허용하는 구문

yongol 시험에서는 거의 쓰지 않지만 파서는 받는다.

- 요청 섹션: `[Query]`(=`[QueryStringParams]`), `[Form]`(=`[FormParams]`), `[Multipart]`(=`[MultipartFormData]`, 파일은 `field: file,a.png; image/png`), `[Cookies]`, `[BasicAuth]`(`user: password` 한 줄), `[Options]`. 섹션 줄은 `이름: 값`(헤더와 같은 꼴).
- 응답 섹션: `[Captures]`, `[Asserts]`만.
- `[Options]` 이름: `aws-sigv4 cacert cert compressed connect-to connect-timeout delay insecure http1.0 http1.1 http2 http3 ipv4 ipv6 key limit-rate location location-trusted max-redirs netrc netrc-file netrc-optional output path-as-is proxy repeat resolve retry retry-interval skip unix-socket user verbose very-verbose variable`. 참거짓은 `true`/`false`, 시간은 정수 + `ms`·`s`·`m`(예 `delay: 500ms`), 변수 정의는 `variable: name=value`(이름 `getEnv`·`newDate`·`newUuid` 금지).

```hurl ok tests/scenario-options.hurl
GET {{host}}/search
[Query]
q: hurl
page: 1
[Options]
retry: 3
retry-interval: 500ms
variable: limit=10
HTTP 200
```

## 5. 자주 틀리는 것

| 틀린 꼴 | 바른 꼴 | 진단 |
|---|---|---|
| `[Assert]`, `[Capture]` | `[Asserts]`, `[Captures]` | `HUP-002` |
| `get {{host}}/users` | `GET {{host}}/users` | `HUP-002` |
| `HTTP 200 OK` | `HTTP 200` | `HUP-002` |
| `jsonpath $.id == 1` | `jsonpath "$.id" == 1` | `HUP-002` |
| `[Asserts]`를 `HTTP` 줄 앞에 | `HTTP 200` 다음에 `[Asserts]` | `HUP-002` |
| JSON 본문 뒤에 헤더 | 헤더 → 본문 순 | `HUP-002` |
| JSON 끝 쉼표 `{"a": 1,}` | `{"a": 1}` | `HUP-002` |
| `jsonpath "$.role" == admin` (따옴표 없는 글) | `jsonpath "$.role" == "admin"` | `HUP-002` |
| `{{user id}}`, `{{order.id}}` | `{{user_id}}` | `HUP-003` |
| 한 응답에 `[Asserts]` 두 번 | 한 섹션에 모으기 | `HUP-003` |
| 헤더 값 `Bearer abc#1` | `Bearer abc\#1` | 진단 없음, `#1`이 주석으로 사라짐 |
| `[Query]` 다음 줄에 헤더 | 헤더는 섹션 앞에 | 진단 없음, 헤더가 쿼리 매개변수가 됨 |
| 파일마다 로그인 생략 | 파일마다 로그인 후 토큰 캡처 | `HUOAL-002`(lint), 실행 때 401 |
| 시험 폴더에 `smoke.hurl` 없음 | `tests/smoke.hurl`에 op마다 요청 하나 | `HUOAV-008` |

- `.feature`(Gherkin) 파일은 쓰지 않는다. 시험은 `.hurl`만. 시험 폴더(하위 폴더 포함)에 `.feature` 파일이 남아 있으면 `HUP-004`(읽지 않으니 그 시나리오는 돌지 않는다). `.hurl`로 옮겨 쓰고 지운다.
- `HUP-003`은 Hurl이 받아들이지만 읽고 버리는 글이다. 파일은 실행되지만 뜻이 쓴 것과 다르므로 고친다.
