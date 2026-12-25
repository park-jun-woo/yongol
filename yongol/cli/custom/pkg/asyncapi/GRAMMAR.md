# AsyncAPI 문법서

용골이 읽는 AsyncAPI 파일을 처음부터 바르게 쓰기 위한 안내다. AsyncAPI는 메시지로 주고받는 입구의 계약이다. 어떤 메시지를 받고(receive), 무엇으로 답하고(reply), 무엇을 먼저 보내는지(send)를 정한다. 9절까지는 파일 하나의 문법이고, 10절은 다른 명세 문서와 맞춰야 하는 것, 11절은 이 문서로 생성되는 코드다.

## 1. 판과 출처

판은 **3.1.0** 하나다. `asyncapi: 3.1.0`이 아니면 AAP-006만 내고 나머지는 보지 않는다.

- 명세: https://www.asyncapi.com/docs/reference/specification/v3.1.0
- 명세 원문: https://github.com/asyncapi/spec/blob/v3.1.0/spec/asyncapi.md
- WebSocket 바인딩: https://github.com/asyncapi/bindings/blob/master/websockets/README.md (용골은 바인딩을 받지 않는다)

공식 JSON Schema로 먼저 검증하고(AAV-001), 통과한 문서에만 용골의 부분집합 규칙을 본다. 단계마다 진단이 있으면 거기서 멈춘다. 고친 뒤 다시 검사하면 다음 단계의 진단이 나올 수 있다.

## 2. 파일 위치와 YAML

app마다 하나, `<app>/api/asyncapi.yaml`이다.

- YAML 문서 하나만 둔다(`---` 뒤의 둘째 문서는 AAP-003).
- 같은 키를 두 번 쓰지 않는다(AAP-004). 병합 키 `<<`와 별칭 `*이름`은 받지 않는다(AAP-005). 정의를 함께 쓰려면 `components`와 `$ref`를 쓴다.
- 키는 문자열이다. 수·불리언·null로 읽히는 키는 따옴표로 감싼다(AAP-002).
- `info.version`은 문자열이다. `"1.0"`처럼 따옴표를 친다.

## 3. 역할은 protocol이 정하지 않는다

`protocol`은 무엇으로 주고받는지만 말한다. 이 app이 접속을 받는지는 manifest의 `backend.controller`가, 접속하는지는 업무가 정한다.

| `servers.<이름>.protocol` | `backend.controller` | 이 app은 | 용골이 하는 일 |
|---|---|---|---|
| `ws`, `wss` | `asyncapi`가 있다 | **WebSocket 서버**다. 접속을 받는다 | 4~8절의 규칙을 모두 보고 서버를 생성한다(11절) |
| `ws`, `wss` | `asyncapi`가 없고, 업무가 `yongol/async`의 `Frames`를 부른다 | 바깥 WebSocket 서버에 접속하는 **클라이언트**다 | 같은 규칙에 9절을 더해 보고 메시지를 읽고 쓰는 코드를 생성한다(11절). 접속은 만들지 않는다 |
| 그 밖의 값(`kafka`, `amqp`, `mqtt` …) | `asyncapi`가 있다 | 그 밖의 중개자의 클라이언트다 | 9절의 셋만 본다. 코드를 만들지 않는다 |
| 나머지 | `asyncapi`가 없다 | | 읽지 않는다. 틀린 문서도 진단하지 않는다 |

- `RECEIVE` path나 `yongol/async` 참조가 있는데 `asyncapi` 선언도 `Frames` 호출도 없으면, 서버의 선언을 빠뜨렸거나 클라이언트의 `Frames`를 빠뜨린 것이다. 문서를 읽지 않고 FTAAV-001과 YGV-034로 알린다.
- `backend.controller`는 프로젝트 전체의 값이라 서버 app과 클라이언트 app을 한 프로젝트에 함께 두지 못한다.
- `backend.ws`가 있는데 `controller`에 `asyncapi`가 없으면 클라이언트로 보지 않는다. 서버를 열려던 것이므로 MFV-080이다.
- `yongl asyncapi check`에 파일이나 app 폴더를 주면 manifest를 모르므로 서버 문서로 본다. 바른 클라이언트 문서는 이 검사도 통과한다. 클라이언트의 규칙까지 보려면 명세 폴더를 준다.

한 문서에 `ws`·`wss`와 다른 protocol을 섞지 않는다. `servers`는 꼭 적는다. `ws`·`wss` 문서의 `servers`에는 항목이 정확히 하나다(AAV-003). `WS`처럼 대문자로 쓰지 않는다.

`action`은 언제나 **이 app의 관점**이다. `receive`는 이 app이 받는 것, `send`는 이 app이 보내는 것이다. 상대의 관점으로 뒤집어 적지 않는다. 같은 메시지가 서버의 문서에서 `receive`이면 클라이언트의 문서에서는 `send`다.

## 4. 서버 문서의 전체 모양

```yaml ok api/asyncapi.yaml
asyncapi: 3.1.0
info: {title: relay, version: "0.1.0"}
defaultContentType: application/json
servers:
  main:
    host: 127.0.0.1:8443
    protocol: wss
    security:
      - $ref: '#/components/securitySchemes/bearer'
channels:
  relay:
    address: /ws
    x-yongol-error: rejected
    messages:
      subscribe: {$ref: '#/components/messages/subscribe'}
      subscribed: {$ref: '#/components/messages/subscribed'}
      unsubscribe: {$ref: '#/components/messages/unsubscribe'}
      delivery: {$ref: '#/components/messages/delivery'}
      rejected: {$ref: '#/components/messages/rejected'}
operations:
  Subscribe:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/subscribe'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/subscribed'}]
  Unsubscribe:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/unsubscribe'}]
  Deliver:
    action: send
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/delivery'}]
components:
  securitySchemes:
    bearer: {type: http, scheme: bearer}
  schemas:
    topic: {type: string, minLength: 1, maxLength: 200}
  messages:
    subscribe:
      summary: 주제를 구독한다
      correlationId: {location: $message.payload#/request_id}
      payload:
        type: object
        required: [type, request_id, topic]
        additionalProperties: false
        properties:
          type: {const: subscribe}
          request_id: {type: string}
          topic: {$ref: '#/components/schemas/topic'}
    subscribed:
      correlationId: {location: $message.payload#/request_id}
      payload:
        type: object
        required: [type, request_id, topic]
        properties:
          type: {const: subscribed}
          request_id: {type: string}
          topic: {$ref: '#/components/schemas/topic'}
    unsubscribe:
      payload:
        type: object
        required: [type, topic]
        additionalProperties: false
        properties:
          type: {const: unsubscribe}
          topic: {$ref: '#/components/schemas/topic'}
    delivery:
      payload:
        type: object
        required: [type, topic, body]
        properties:
          type: {const: delivery}
          topic: {$ref: '#/components/schemas/topic'}
          body: {type: object}
    rejected:
      correlationId: {location: $message.payload#/request_id}
      payload:
        type: object
        required: [type, status, code, message]
        properties:
          type: {const: rejected}
          status: {type: integer}
          code: {type: string}
          message: {type: string}
          request_id: {type: string}
```

- 채널은 접속 하나다. `address`는 접속 경로이고 필수다. `/`로 시작하는 고정된 경로만 쓴다. `{매개변수}`, `?`, `#`, 끝의 `/`는 받지 않고, 두 채널이 같은 주소를 쓰지 않는다(AAV-007). app끼리도 겹치지 않는다(app의 `route_prefix` + `address`, AAV-014).
- `host`는 문서용이다. 호스트와 포트만 적고 경로나 `wss://`를 붙이지 않는다(AAV-003).
- 오퍼레이션의 키는 PascalCase다(AAV-008).
- 오퍼레이션 하나에 메시지 하나다. `messages`를 생략하면 "채널의 모든 메시지"라는 뜻이고 `[]`는 "메시지 없음"이라는 뜻이다. 둘 다 하나가 아니면 AAV-009다. 늘 하나를 적는다.
- 채널에 적은 메시지는 모두 쓰여야 한다. 어느 오퍼레이션도 받거나 답하거나 보내지 않고 `x-yongol-error`도 아니면 AAV-009다.

### `$ref`가 가리키는 곳

| 자리 | 가리키는 곳 |
|---|---|
| `operations.*.channel`, `reply.channel` | `#/channels/<채널>` |
| `operations.*.messages`, `reply.messages`의 항목 | `#/channels/<채널>/messages/<키>` (**`components`가 아니다**) |
| `channels.*.messages.<키>` | `#/components/messages/<이름>` (그 자리에 바로 적어도 된다) |
| `servers.*.security`의 항목 | `#/components/securitySchemes/<이름>` (그 자리에 바로 적어도 된다) |
| payload 안의 스키마 | `#/components/schemas/<이름>` |

모두 같은 파일 안이다. 그 밖의 객체(서버, 채널, 오퍼레이션, reply, correlationId, `components`의 메시지와 보안 스킴)는 `$ref`로 적지 않고 제자리에 적는다. `$ref` 옆에 적은 키는 명세가 무시하므로 받지 않는다. 스키마가 속성이나 항목을 거치지 않고 자기 자신으로 돌아오면 안 된다. 어기면 AAV-002다.

### payload

payload는 JSON Schema draft-07이다. 프레임 하나가 JSON 객체 하나이므로 맨 위는 `type: object`다(AAV-010).

- 업무가 읽는 속성은 payload 맨 위의 `properties`에 적은 것뿐이다. `allOf`·`oneOf` 안에만 적은 속성은 속성 목록에 들지 않는다. 맨 위 `required`의 이름은 모두 `properties`에 있어야 한다.
- 속성 이름은 kebab-case 맥락 키가 된다(`occurred_at`, `occurredAt` → `occurred-at`). 두 속성이 같은 키가 되거나 키로 쓸 수 없는 이름(한글, 숫자로 시작하는 이름)이면 AAV-010이다.
- `pattern`은 Go(RE2)가 돌릴 수 있는 정규식이어야 한다. 앞보기 `(?=…)`는 AAV-001이다.
- draft-07에 없는 키워드(`nullable`, `$defs`, `unevaluatedProperties`)와 `$id`, `$schema`, `definitions`, `discriminator`는 받지 않는다. null을 허용하려면 `type: [string, "null"]`로 쓴다.

## 5. 받는 것과 받지 않는 것 (`ws`·`wss` 문서)

표에 없는 키는 AAV-004다. 조용히 무시하는 키는 없다.

| 객체 | 받는 키 | 받지 않는 키의 예 |
|---|---|---|
| 루트 | `asyncapi`, `info`, `defaultContentType`, `servers`, `channels`, `operations`, `components` | `id` |
| `info` | `title`, `version`, `description` | `contact`, `license`, `tags`, `externalDocs`, `termsOfService` |
| 서버 | `host`, `protocol`, `security` | `pathname`, `variables`, `bindings`, `protocolVersion`, `description` |
| 채널 | `address`, `messages`, `x-yongol-error` | `parameters`, `servers`, `bindings`, `description` |
| 오퍼레이션 | `action`, `channel`, `messages`, `reply` | `security`, `traits`, `bindings`, `description` |
| `reply` | `channel`, `messages` (둘 다 필수) | `address` |
| 메시지 | `payload`(필수), `name`, `title`, `summary`, `description`, `contentType`, `correlationId` | `headers`, `traits`, `bindings`, `examples`, `tags` |
| `correlationId` | `location` | `description` |
| payload | JSON Schema draft-07 키워드, `deprecated`, `externalDocs` | `schemaFormat`·`schema`(Multi Format Schema), `discriminator` |
| `components` | `messages`, `schemas`, `securitySchemes` | 나머지 모두 |

- `contentType`과 `defaultContentType`은 `application/json`만 받는다. 적지 않으면 그것으로 본다.
- 보안 스킴은 `{type: http, scheme: bearer}`(`bearerFormat`은 생략하거나 `JWT`)와 `{type: X509}`(클라이언트 인증서), `{type: httpApiKey, in: header, name: X-API-Key}`(API 키)만 받는다. API 키의 자리는 헤더뿐이고 `name`은 `Authorization`이 아니어야 한다(AAV-006). `security`는 대안 목록이다. 하나만 만족하면 접속된다. 생략하거나 `[]`이면 누구나 접속한다.
- 인증은 접속할 때 한 번이다. 그래서 오퍼레이션에는 `security`를 적지 않는다.
- `x-yongol`로 시작하는 키는 채널의 `x-yongol-error` 하나뿐이다(AAV-005). 그 밖의 `x-*` 키는 작성자의 것이라 그대로 둔다.

## 6. 프레임 가르기

텍스트 프레임 하나에 UTF-8 JSON 객체 하나가 온다. 명세는 "채널로 오는 메시지는 그 채널의 메시지 가운데 하나에만 맞아야 한다"고 정한다. 용골은 이것을 검사로 보장한다.

**같은 채널의 receive 메시지는 둘씩 견주어, 둘 다 `required`이고 둘 다 `const`인데 값이 다른 속성이 하나 이상 있어야 한다**(AAV-011).

- 관례는 `type: {const: <메시지 이름>}`이다. 이름은 자유이고 따로 선언하지 않는다.
- `const`는 문자열·수·불리언이어야 한다. `enum: [subscribe]`나 `type: string`은 가르는 데 쓰이지 않는다.
- `1`과 `1.0`은 같은 값이다.
- receive 메시지가 하나뿐인 채널에는 필요 없다.

## 7. 답, 거절, correlationId

### 답

`reply`는 receive에만 쓴다. 채널은 오퍼레이션과 같은 채널, 메시지는 정확히 하나다(AAV-009). `reply`가 없으면 업무가 끝나도 아무것도 보내지 않는다.

### 거절

채널의 `x-yongol-error`에 그 채널의 메시지 키를 적으면 거절을 그 메시지로 알리고 연결을 유지한다. 적지 않으면 거절할 때 연결을 닫는다. 생성 코드가 이 메시지를 채우므로 payload에는 다음 속성만 둘 수 있다(AAV-012).

| 속성 | 꼴 | 채우는 값 |
|---|---|---|
| 아무 이름 | `const` | 적은 값 |
| `status` | `type: integer` | 상태 코드(400, 403, 500 …) |
| `code` | `type: string` | 오류 코드. 없으면 빈 문자열 |
| `message` | `type: string` | 설명 |
| `correlationId`가 가리키는 속성 | `string` 또는 `integer`, **`required`에 넣지 않는다** | 요청의 값. 요청에 없었으면 뺀다 |

`status`·`code`·`message`에는 `enum`, `maxLength` 같은 제약을 걸지 않는다. 쓰지 않는 것은 빼도 된다.

### correlationId

요청의 값을 답에 옮겨 적어 짝을 맞춘다(AAV-013).

- `location`은 `$message.payload#/<속성>` 꼴만 받는다. 맨 위 속성이고 형은 `string`이나 `integer`다. `$message.header#/…`는 받지 않는다.
- 요청과 답 **양쪽**에 적고 형을 맞춘다. 속성 이름은 달라도 된다. 한쪽에만 적지 않는다.
- 답이 그 속성을 `required`로 요구하면 요청도 `required`여야 한다.
- 답이 없는 receive는 거절 메시지에 `correlationId`가 있을 때만 적는다.
- send 메시지에는 적지 않는다.

## 8. 서버가 먼저 보내기

요청의 답이 아니라 서버가 먼저 보내는 메시지는 `action: send` 오퍼레이션으로 적는다. 메시지는 하나이고 `reply`는 없다. 클라이언트가 그 메시지에 답한다면 그 답은 따로 receive 오퍼레이션이다.

다음은 통문(Tongmun)의 메시지 계약 v1이다. 토문이 등록·발행·수신 확인을 보내고, 서버가 답하고, `delivery`는 서버가 먼저 보낸다. `ack`는 `delivery`에 대한 클라이언트의 확인이므로 receive다.

```yaml ok api/tongmun.yaml
asyncapi: 3.1.0
info: {title: tongmun, version: "1", description: 통문 메시지 계약 v1}
defaultContentType: application/json
servers:
  main:
    host: 127.0.0.1:8443
    protocol: wss
    security:
      - $ref: '#/components/securitySchemes/clientCertificate'
channels:
  relay:
    address: /ws
    x-yongol-error: error
    messages:
      register: {$ref: '#/components/messages/register'}
      registered: {$ref: '#/components/messages/registered'}
      unregister: {$ref: '#/components/messages/unregister'}
      unregistered: {$ref: '#/components/messages/unregistered'}
      publish: {$ref: '#/components/messages/publish'}
      accepted: {$ref: '#/components/messages/accepted'}
      delivery: {$ref: '#/components/messages/delivery'}
      ack: {$ref: '#/components/messages/ack'}
      acked: {$ref: '#/components/messages/acked'}
      error: {$ref: '#/components/messages/error'}
operations:
  Register:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/register'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/registered'}]
  Unregister:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/unregister'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/unregistered'}]
  Publish:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/publish'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/accepted'}]
  Deliver:
    action: send
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/delivery'}]
  Ack:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/ack'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/acked'}]
components:
  securitySchemes:
    clientCertificate: {type: X509}
  schemas:
    topics: {type: array, items: {type: string}}
    occurredAt: {type: string, format: date-time}
  messages:
    register:
      payload:
        type: object
        required: [type, version, instance, publish, subscribe]
        properties:
          type: {const: register}
          version: {const: 1}
          instance: {type: string}
          publish: {$ref: '#/components/schemas/topics'}
          subscribe: {$ref: '#/components/schemas/topics'}
    registered:
      payload:
        type: object
        required: [type, version, instance]
        properties:
          type: {const: registered}
          version: {const: 1}
          instance: {type: string}
    unregister:
      payload:
        type: object
        required: [type, version, instance]
        properties:
          type: {const: unregister}
          version: {const: 1}
          instance: {type: string}
    unregistered:
      payload:
        type: object
        required: [type, version, instance]
        properties:
          type: {const: unregistered}
          version: {const: 1}
          instance: {type: string}
    publish:
      payload:
        type: object
        required: [type, version, id, publisher, topic, occurred_at, subject, payload]
        properties:
          type: {const: publish}
          version: {const: 1}
          id: {type: string}
          publisher: {type: string}
          topic: {type: string}
          occurred_at: {$ref: '#/components/schemas/occurredAt'}
          subject: {type: string}
          payload: {type: object}
    accepted:
      payload:
        type: object
        required: [type, version, instance, publisher, id]
        properties:
          type: {const: accepted}
          version: {const: 1}
          instance: {type: string}
          publisher: {type: string}
          id: {type: string}
    delivery:
      payload:
        type: object
        required: [type, version, publisher, id, topic, occurred_at, subject, payload]
        properties:
          type: {const: delivery}
          version: {const: 1}
          publisher: {type: string}
          id: {type: string}
          topic: {type: string}
          occurred_at: {$ref: '#/components/schemas/occurredAt'}
          subject: {type: string}
          payload: {type: object}
    ack:
      payload:
        type: object
        required: [type, version, publisher, id]
        properties:
          type: {const: ack}
          version: {const: 1}
          publisher: {type: string}
          id: {type: string}
    acked:
      payload:
        type: object
        required: [type, version, publisher, id]
        properties:
          type: {const: acked}
          version: {const: 1}
          publisher: {type: string}
          id: {type: string}
    error:
      payload:
        type: object
        required: [type, version, code]
        properties:
          type: {const: error}
          version: {const: 1}
          code: {type: string}
```

`version`은 모든 메시지에서 같은 값이라 프레임을 가르지 못한다. 가르는 것은 `type`이다.

## 9. 바깥 서버에 접속하는 클라이언트

### WebSocket 서버의 클라이언트

`backend.controller`에 `asyncapi`가 없고 업무가 `yongol/async`의 `Frames`를 부르는 app의 `ws`·`wss` 문서다. 서버 문서와 같은 규칙(4~7절)을 지키고 다음이 다르다.

- `host`와 `address`는 바깥 서버의 것이다. 실제로 접속할 주소는 사용자 코드가 정한다.
- `address`는 물리 경로다. 중개자가 경로 하나로 여러 주제를 나르면 채널도 하나이고, 주제는 payload의 속성에 `const`로 적어 메시지마다 가른다(6절). 주제마다 채널을 만들지 않는다.
- `security`는 이 app이 내미는 것이다. `X509`는 TLS에만 있으므로 `ws`와 함께 쓰지 않는다(AAV-003).
- 받은 메시지에 곧바로 답하는 것은 `reply`로, 업무가 먼저 보내거나 답 말고 더 보내는 것은 `action: send`로 적는다. 보낸 것에 서버가 답하면 그 답은 따로 receive 오퍼레이션이다.
- 거절은 서버가 하는 것이므로 `x-yongol-error`를 적지 않는다(AAV-003). 서버가 보내는 거절 메시지는 receive로 받는다.
- send 오퍼레이션의 이름으로 `Funcs`, `Hub`, `Frames`, `Init`은 쓸 수 없다(AAV-008).
- 채널마다 업무 하나가 `yongol/async`의 `Frames`를 그 `address`로 불러야 한다. 부르지 않은 채널이 있으면 그 메시지가 업무에 닿지 못하므로 AAV-003이다. app에 채널이 여럿이면, 받는 메시지가 없는 채널은 send를 부르는 것으로 충분하다(10절).

```yaml ok api/client.yaml
asyncapi: 3.1.0
info: {title: worker, version: "0.1.0"}
defaultContentType: application/json
servers:
  broker:
    host: broker.example.org:8443
    protocol: wss
    security: [{$ref: '#/components/securitySchemes/certificate'}]
channels:
  broker:
    address: /ws
    messages:
      workRequested: {$ref: '#/components/messages/workRequested'}
      workDone: {$ref: '#/components/messages/workDone'}
      workCanceled: {$ref: '#/components/messages/workCanceled'}
      ack: {$ref: '#/components/messages/ack'}
operations:
  Work:
    action: receive
    channel: {$ref: '#/channels/broker'}
    messages: [{$ref: '#/channels/broker/messages/workRequested'}]
    reply:
      channel: {$ref: '#/channels/broker'}
      messages: [{$ref: '#/channels/broker/messages/workDone'}]
  Cancel:
    action: receive
    channel: {$ref: '#/channels/broker'}
    messages: [{$ref: '#/channels/broker/messages/workCanceled'}]
  Ack:
    action: send
    channel: {$ref: '#/channels/broker'}
    messages: [{$ref: '#/channels/broker/messages/ack'}]
components:
  securitySchemes:
    certificate: {type: X509}
  messages:
    workRequested:
      correlationId: {location: $message.payload#/id}
      payload:
        type: object
        required: [type, topic, id, payload]
        properties:
          type: {const: delivery}
          topic: {const: work.requested}
          id: {type: string}
          payload: {type: object, required: [job], properties: {job: {type: string}}}
    workDone:
      correlationId: {location: $message.payload#/reply_to}
      payload:
        type: object
        required: [type, topic, reply_to, payload]
        properties:
          type: {const: publish}
          topic: {const: work.done}
          reply_to: {type: string}
          payload: {type: object, required: [outcome], properties: {outcome: {type: string}}}
    workCanceled:
      payload:
        type: object
        required: [type, topic, id]
        properties:
          type: {const: delivery}
          topic: {const: work.canceled}
          id: {type: string}
    ack:
      payload:
        type: object
        required: [type, id]
        properties: {type: {const: ack}, id: {type: string}}
```

### 그 밖의 중개자

`protocol`이 `ws`·`wss`가 아니면 이 app은 그 중개자의 클라이언트다. 받지 않는 키의 표(5절)는 적용하지 않는다. 바인딩, 헤더, 매개변수, 트레이트를 명세대로 쓸 수 있다. 검사는 셋뿐이다.

1. 공식 JSON Schema(AAV-001). 모든 서버가 `ws`·`wss`가 아니어야 한다(AAV-003).
2. 문서 안 `$ref`(`#/…`)가 풀린다(AAV-002). 문서 밖을 가리키는 `$ref`는 읽지 않고 그대로 둔다.
3. 최상위 오퍼레이션의 `channel`은 최상위 채널을, `messages`는 그 채널의 메시지를 가리킨다. `reply`와 채널의 `servers`도 같다(AAV-002).

```yaml ok api/broker.yaml
asyncapi: 3.1.0
info: {title: billing, version: "1.0.0"}
servers:
  events: {host: 'broker.example.org:9092', protocol: kafka}
channels:
  orders:
    address: orders.v1
    messages:
      placed: {$ref: '#/components/messages/placed'}
    bindings:
      kafka: {partitions: 12}
operations:
  onOrderPlaced:
    action: receive
    channel: {$ref: '#/channels/orders'}
    messages: [{$ref: '#/channels/orders/messages/placed'}]
components:
  messages:
    placed:
      headers:
        type: object
        properties: {trace: {type: string}}
      payload:
        type: object
        properties: {order_id: {type: string}}
```

## 10. 다른 문서와의 대조

`yongl check`가 app 안에서 맞춘다. `ws`·`wss` 문서만 대상이고, AAMFV-001과 AAV-014는 서버 문서만 본다. `yongl asyncapi check`는 이 파일만 본다.

| 코드 | 맞춰야 하는 것 |
|---|---|
| FTAAV-001 | receive 오퍼레이션마다 같은 이름의 features op가 있고 `path`가 `RECEIVE <address>`다. 거꾸로도 같다. 여러 op가 한 주소를 함께 쓴다 |
| FTAAV-002 | op의 `public: true`는 서버에 `security`가 없을 때만, 그리고 그때는 모든 op에 쓴다 |
| AATGV-001 | receive 오퍼레이션마다 같은 이름의 TANGDOWN 업무가 정확히 하나 있다 |
| AATGV-002 | 업무가 읽는 `맥락["request"]["<키>"]`는 메시지 payload의 최상위 속성이다(kebab-case). 메시지에는 `query`가 없다. features op가 `diagnostics`를 선언하면 키 `catalog`는 예약이다 |
| AATGV-003 | `reply`가 있으면 업무가 `response`.`JSON`으로 답하고, 없으면 답하지 않는다. 인자는 답 메시지의 속성이고 required를 모두 적는다. `const` 속성과 `correlationId` 속성은 생성 코드가 채우므로 적지 않아도 된다. 글자 그대로 적은 값은 `const`와 형이 맞아야 한다(맥락에서 읽은 값은 보지 않는다) |
| AATGV-004 | `yongol/async` do의 `payload`가 send 메시지의 속성과 맞는다. 글자 그대로 적은 값은 AATGV-003과 같이 본다 |
| AAMFV-001 | manifest에 `backend.ws`가 있고, `wss`면 `tls`가, `ws`면 `tls` 없음이, `X509`면 `client_ca_env`가, `bearer`면 `backend.auth`가, `httpApiKey`면 `backend.auth.api_key`가 맞는다 |
| AAV-014 | app끼리 `route_prefix`와 `address`를 이은 경로가 겹치지 않는다 |

업무에서 먼저 보내기:

```markdown
## tangdown:참조
- `알림` 은 `yongol/async` 에서 참조한다

## tangdown:업무
- `Say` 를 한다면
  1. {to: 맥락["request"]["to"], payload: {body: 맥락["request"]["body"]}} 로 `알림`.`News` 해서 {sent: 맥락["sent"]} 에 쓴다
```

서버의 `to`는 연결 id이고, 그 연결의 업무가 `맥락["client"]["connection"]`으로 얻는다. 연결이 이미 없으면 `sent`가 false다(오류가 아니다). `sent`를 받지 않으면 YGL-005다. send 오퍼레이션이 아닌 이름을 부르면 YGV-034다.

send operation의 이름으로 `Funcs`와 `Hub`는 쓸 수 없다(AAV-008, 생성 코드가 쓰는 이름이다). `to`는 그 operation의 채널에 접속한 연결이어야 한다. 다른 채널의 연결이면 보내지 않고 업무가 오류로 끝난다.

클라이언트에서는 `to`와 `sent`가 없다. 연결을 용골이 쥐지 않으므로 do는 `payload`를 검사하고 프레임 `frame`(`[]byte`)으로 만들어 줄 뿐이고, 내보내는 것은 사용자 코드다.

```markdown
## tangdown:참조
- `메시지` 는 `yongol/async` 에서 참조한다
- `연결` 은 `consumer/pkg/link` 에서 참조한다

## tangdown:업무
- `Cancel` 을 한다면
  1. {payload: {id: 맥락["request"]["id"]}} 로 `메시지`.`Ack` 해서 {frame: 맥락["frame"]} 에 쓴다
  2. {frame: 맥락["frame"]} 로 `연결`.`Write` 한다
```

받은 프레임을 업무로 보내는 길은 `Frames`가 내준다. 접속을 쥐는 명령의 업무가 이것을 사용자 코드에 넘긴다(11절).

```markdown
- `Serve` 를 한다면
  1. {address: "/ws"} 로 `메시지`.`Frames` 해서 {receive: 맥락["receive"], send: 맥락["send"]} 에 쓴다
  2. {receive: 맥락["receive"], send: 맥락["send"]} 로 `연결`.`Serve` 한다
```

**서버의 트랜잭션 안에서 부른 보내기는 커밋이 성공한 뒤에 부른 순서대로 나간다.** 롤백, 커밋 실패, 취소, 패닉이면 하나도 나가지 않는다. HTTP 요청, 명령, 큐 처리자, 받은 메시지 가운데 무엇이 부른 업무든 같다. 쓰기 쿼리가 없는 업무와 `transaction: false`인 op에는 트랜잭션이 없으므로 부르는 즉시 나간다. 한 트랜잭션이 미루는 양은 32 MiB까지이고 넘으면 업무의 오류다. **순서는 한 트랜잭션 안에서만 정해진다.** 두 트랜잭션의 메시지는 섞일 수 있고, 먼저 커밋한 것이 먼저 간다는 보장도 없다. 순서가 필요하면 메시지에 번호를 넣는다.

- `sent`가 true면 부른 때 그 연결이 열려 있었고, 메시지가 그 연결의 보낼 차례에 들었거나 커밋 뒤에 든다는 뜻이다. **상대가 받았다는 뜻이 아니다.** 받은 것을 알아야 하면 상대의 확인을 receive로 적는다.
- 한 연결로 가는 프레임은 차례에 든 순서대로 나간다. 받은 메시지의 업무가 같은 연결에 보낸 것은 그 메시지의 답보다 먼저 간다.
- 보내는 업무는 상대가 읽기를 기다리지 않는다. 한 연결에 밀리는 양은 8 MiB까지다. 트랜잭션 밖에서는 2초까지 자리를 기다리고, 그래도 없으면 그 연결을 끊고 `sent`는 false다. 커밋 뒤에는 기다리지 않고 바로 끊으므로, 한 트랜잭션에서 한 연결로 8 MiB 넘게 보내지 않는다.
- app 하나의 모든 연결에 밀린 양은 256 MiB까지다. 넘으면 아직 받지 못한 프레임이 있는 연결에는 자리가 없는 것으로 보고 위와 같이 한다. 밀린 것이 없는 연결에는 그대로 보낸다.
- payload가 메시지에 맞지 않으면 부른 자리에서 업무의 오류다.

features의 `publish`와 `topics`는 프로세스 안 메모리 큐다. 이 문서의 메시지와는 이름도 자리도 따로이고 서로 대조하지 않는다. 받은 메시지를 큐에 넣거나 큐의 메시지를 내보내려면 업무에 적는다.

## 11. 생성되는 코드

### 서버

`yongl gen`은 서버 문서(`ws`·`wss`)마다 WebSocket 서버 코드를 만든다. 모든 app이 `backend.ws.port` 하나를 함께 쓴다. `opencli`도 선언한 프로젝트에서는 명령이 `yongol/serve`.`Run`으로 서버를 띄우고, 아니면 `cmd/main.go`가 띄운다.

- 접속 경로는 app의 `route_prefix` + `address`다. 끝에 `/`를 더한 주소는 404다. app에 `domains`가 있으면 그 호스트로 온 접속만 받는다. 브라우저가 보낸 `Origin`은 접속한 호스트와 같아야 한다.
- 인증은 연결을 열기 전에 한다. `security`의 대안을 하나도 만족하지 못하면 401이다. `bearer` 토큰은 `Authorization: Bearer` 헤더로만 받는다. app에 `roles`가 있으면 토큰의 역할이 그 안에 있어야 하고 아니면 403이다. 인증서만으로는 이 역할 검사를 통과하지 못한다.
- `httpApiKey`의 헤더가 있으면 그 키만으로 정한다. 키가 틀리면 맞는 토큰이나 인증서가 함께 있어도 401이고, 역할은 키 주인의 것을 본다. 키를 찾을 DB에 닿지 못하면 503이다. 권한(`scopes`)을 적을 자리는 이 계약에 없으므로 업무가 `맥락["current-claim"]["scopes"]`로 정한다. 이미 열린 연결은 키를 폐기해도 닫히지 않는다.
- `X509`는 인증서가 `client_ca_env`의 CA로 확인되는지만 본다. 누구를 받아들일지는 업무가 `맥락["client"]`의 `cert-uri`, `cert-sha256`, `cert-subject`로 정한다.
- `wss`의 최소 버전은 TLS 1.3이다. 인증서와 키의 자리는 manifest에 환경 변수의 이름으로 적는다(manifest GRAMMAR.md "TLS").
- 한 연결의 메시지는 받은 순서대로 하나씩 처리한다. 입력은 업무를 부르기 전에, 답은 보내기 전에 스키마로 검증한다.
- 어느 깊이든 한 객체에 같은 키가 둘이면 메시지로 보지 않는다. 읽는 쪽마다 다른 값을 고를 수 있기 때문이다.
- 스키마가 정한 자리의 수는 int64나 float64다. 소수점과 지수가 없는 수가 64비트 부호 있는 정수의 범위를 넘으면 400으로 거절한다. 그런 값은 문자열로 주고받는다.
- 스키마가 이름을 정하지 않은 자리(`{type: object}`의 안 등)의 수도 값이 같은 int64나 float64다(`1.0`은 `1`, `1e3`은 `1000`, `1.50`은 `1.5`). 그래야 규칙에서 `1.0`과 `1`이 같다. 둘 다 그 값을 정확히 담지 못할 때만 Go 형이 `json.Number`이고 원문 표기를 지킨다(`18446744073709551616`). 그래서 `맥락["request"]`에서 읽은 것을 다시 보내면 값은 같지만 표기는 바뀔 수 있다(`1.0` → `1`). 글자까지 그대로 넘기려면 아래 `async.Frame`의 원문을 쓴다. 자릿수나 지수가 1000을 넘는 수는 400이다.
- 업무가 거절하면 7절의 거절 메시지를 보낸다. 메시지가 아닌 프레임(텍스트가 아님, JSON 객체가 아님, 같은 키)도 상태 400의 거절이다. `x-yongol-error`가 없으면 아래 코드로 연결을 닫는다. 1009는 언제나 닫는다.
- 조용한 상대에게 30초마다 핑을 보내고 75초 동안 아무것도 오지 않으면 끊는다. 상대가 프레임 하나를 30초 안에 받지 않아도 끊는다. 접속은 app마다 10000개, 열기 전의 요청은 동시에 256개까지이고 넘으면 503이다.

| 닫기 코드 | 까닭 |
|---|---|
| 1001 | 서버가 종료한다. 처리 중인 메시지와 답을 마친 뒤 닫는다(기한 10초) |
| 1003 | 텍스트 프레임이 아닌데 `x-yongol-error`가 없다 |
| 1007 | UTF-8이 아니거나 JSON 객체가 아니거나 같은 키가 둘인데 `x-yongol-error`가 없다 |
| 1008 | 4xx 거절인데 `x-yongol-error`가 없다 |
| 1009 | 프레임이 `backend.http.body_limit`(기본 8 MiB)보다 크다 |
| 1011 | 5xx 거절인데 `x-yongol-error`가 없다 |

### 프로젝트가 정하는 접속

명세의 `security`로 다 적을 수 없는 판정(승인 목록, 철회, 한 신원에 연결 하나)은 `custom/pkg`의 Go가 생성 패키지에 함수를 등록해 정한다. 허용 판정은 그 함수가 TANGDOWN 정책을 불러 한다. `서버`.`Run`보다 앞 단계에서 등록한다.

| 등록 | 부르는 때 |
|---|---|
| `internal/serve`의 `OnListen(func(*Listener) error)` | 서버를 만들기 전. `Name`은 `http`나 `ws`다. `Addr`(듣는 주소)을 바꾸고, `Closed`로 그 서버를 빼고, `Plain`으로 `wss`를 루프백 `ws`로 연다 |
| `Hub.OnUpgrade(func(*http.Request, map[string]any) error)` | `security`를 통과한 뒤, 101 전. `*async.Refusal`을 돌려주면 그 상태로 거절한다. 다른 오류는 503이다. 맵에 넣은 값은 `맥락["client"]`에 보인다. 웹소켓이 될 수 없는 요청(426, 다른 `Origin`의 403)에는 부르지 않는다 |
| `Hub.OnOpen(func(Client))`, `Hub.OnClose(func(Client))` | 첫 메시지 전, 닫힌 뒤 |
| `Hub.OnRelay(func(context.Context, Client, *websocket.Conn) error)` | mTLS로 인증하고 `OnUpgrade`가 허가한 뒤 101로 전환한 소켓을 전달한다. 함수가 돌아오면 연결을 닫는다 |
| `Hub.ServeBearerRelay(w, r, limit, authorize, relay)` | 별도 TLS 허브에서 요청별 Bearer 검증을 거쳐 중계한다. `OnRelay`가 등록된 허브는 거절한다 |
| `Hub.OnRefuse(func(Client, Refusal) *Refusal)` | 거절을 알리기 전. 바꾼 거절을 돌려준다. nil이면 연결을 닫는다 |
| `Hub.OnAnswer(func(Client, string, error))` | 답이나 거절을 쓴 뒤, 다음 메시지 전. 둘째 값은 오퍼레이션 이름이다 |

- `Hub`는 `internal/async/<app>`의 변수다. `Hub.Close(id, code, reason)`는 연결을 닫고, `Hub.Send`는 `yongol/async`의 보내기와 같다. `Client.ID`가 연결 id다.
- `async.Frame(ctx)`는 업무가 처리하는 메시지의 원문이다. 보내는 payload와 답에서 문자열 키 맵과 배열 속 `json.RawMessage`는 토큰 사이 공백만 빼고 그대로 나간다. `[]map[string]any`의 원소마다 `"payload": json.RawMessage(data)`를 넣어도 된다. 수의 표기, 키의 이름과 순서, 문자열의 이스케이프가 남고, 안의 키는 바꾸지 않으므로 계약에 적은 이름으로 적는다. 스키마 검증은 그 안까지 한다. 한 객체에 같은 키가 둘이면 받을 때처럼 오류다. 일반 구조체나 자체 JSON 직렬화가 있는 형 안에서는 원문 보존을 보장하지 않는다.
- `Plain`인 서버에는 클라이언트 인증서가 없다. `X509` 자리의 판정을 `OnUpgrade`가 대신하므로, 등록하지 않았거나 주소가 루프백 IP가 아니면 시작하지 않는다. **nil을 돌려주면 인증 없이 허용된다. `r.TLS == nil`이면 훅이 반드시 판정한다.** 서버는 시작할 때 이를 WARN으로 남긴다.
- `OnUpgrade`를 통과해도 연결이 열리지 않을 수 있다(상대가 떠남, 종료). 연결에 딸린 자원은 `OnOpen`에서 잡고 `OnClose`에서 놓는다.
- `OnRelay`는 투명 중계용 허브에만 등록한다. 등록된 허브에서는 검증된 클라이언트 인증서와 `OnUpgrade`가 모두 필요하다. 일반 메시지 처리와 `Hub.Send` 대신 중계 함수가 소켓을 맡는다. 중계 함수는 메시지 종류와 본문 바이트를 그대로 전달하고, 취소되면 업스트림도 닫는다. 업스트림 구성이 빠졌다면 `OnUpgrade`에서 거절한다. 101 이후의 연결 실패는 HTTP 오류로 되돌릴 수 없으므로 중계 함수가 오류를 반환해 연결을 닫는다.
- Bearer 전용 경로는 서버를 시작할 때 별도 `async.NewHub(nil, nil)`을 한 번 만들고, 직접 경로를 대조한 뒤 `ServeBearerRelay`에 응답 작성기와 요청, 양수인 메시지 바이트 한도와 두 함수를 준다. 서버가 끝날 때 같은 허브의 `Shutdown(ctx)`을 호출한다. 연결 수, 쓰기 시한, 무응답 감시, 종료는 mTLS 허브와 같은 방식으로 관리한다.
- Bearer 중계는 TLS 위의 HTTP/1.1 GET과 `Authorization` 헤더 하나를 요구한다. 클라이언트 인증서, `Origin`, 쿠키, 본문, 전송 인코딩이 있으면 거절한다. `authorize func(*http.Request, map[string]any) error`는 101 전에 실제 키와 권한을 확인한다. 허가할 때에만 nil을 반환한다. 요청 취소나 승인 시한이 지난 경우 허가하지 않는다. 허브는 승인 함수가 끝날 때까지 기다리므로 그 함수가 요청 맥락의 취소를 따라야 한다. `relay func(context.Context, async.Client, *websocket.Conn) error`는 승인 후 소켓을 맡는다. 토큰이나 비밀 값을 클라이언트 사실, 오류, 로그에 넣지 않는다.
- 인증 헤더는 대소문자를 포함해 `Bearer `로 시작하고 그 뒤에 RFC 6750의 b64token 문자로 된 키 하나가 온다. 연결을 연 뒤에 허브가 키 만료나 권한 철회를 검사하지 않는다. 서비스는 필요한 시점에 `Hub.Close`로 해당 연결을 닫는다.
- `Close`는 처리 중인 메시지와 답, 이미 차례에 든 프레임을 마친 뒤 닫는다. 트랜잭션의 커밋은 기다리지 않는다.
- 등록한 함수가 패닉하면 그 연결만 1011로 닫는다.

### 클라이언트

`ws`·`wss` 클라이언트 문서마다 `internal/async/<app>`에 `Frames`와 send 오퍼레이션마다 do 하나를 만들고, receive 오퍼레이션을 업무에 잇는다. 네트워크 코드는 없다. 접속, TLS와 인증서, 프레임 크기 상한, 재접속, 수신 확인은 `custom/pkg`가 맡는다.

`Frames`가 내는 값은 이 패키지를 import하지 않고 쓰는 보통 함수다. 사용자 do의 `Usage`에는 형을 따옴표로 감싸 그대로 적는다.

| 값 | 형 | 하는 일 |
|---|---|---|
| `receive` | `func(context.Context, []byte) ([]byte, error)` | 프레임 하나를 6절대로 갈라 스키마로 검증하고 업무를 돌린다. 답이 있으면 correlationId를 옮기고 검증해 부호화한 프레임을, 없으면 nil을 낸다 |
| `send` | `func(string, map[string]any) ([]byte, error)` | 오퍼레이션 이름과 payload(키는 kebab-case와 적은 이름 모두 된다)로 프레임을 만든다. 업무 밖에서 먼저 보낼 때 쓴다 |

`receive`의 오류는 둘로 나뉜다.

- tangstd `pkg/errors`의 `*ServiceError`: 계약에 없거나 스키마에 맞지 않는 프레임은 400이고, 업무가 거절하면 그 상태다. 4xx면 같은 프레임을 다시 받아도 또 실패한다.
- 그 밖의 오류: 이쪽의 고장이다. 다시 배달하는 중개자라면 수신 확인을 하지 않는다.

- `receive`는 연결도 순서도 기억하지 않는다. 순서대로 처리하려면 하나씩 부른다.
- 업무가 부르는 사용자 do에서 생성 패키지 `internal/async`의 `async.Frame(ctx)`(`ctx`는 `tangine.GoContext`)는 처리하는 메시지의 원문이다. 받은 payload를 그대로 저장하거나 넘길 때 쓴다. 보내는 payload와 답의 `json.RawMessage`는 서버와 같은 조건에서 원문이 나간다.
- 업무의 `맥락["client"]`는 비어 있고 `current-claim`은 없다. 이 app에는 접속해 온 사람이 없다.
- 소수점과 지수가 없는 수가 64비트 부호 있는 정수의 범위를 넘으면 서버와 같이 400이다.
- `Frames`를 부르는 업무는 연결만큼 오래 돌므로 트랜잭션을 열지 않는다. 받은 메시지의 업무는 저마다 연다.

## 12. 자주 틀리는 것

| 잘못 | 바르게 | 코드 |
|---|---|---|
| `asyncapi: 3.0.0`, `2.6.0` | `asyncapi: 3.1.0` | AAP-006 |
| 2.x처럼 채널 아래에 `publish`·`subscribe`를 적는다 | 최상위 `operations`에 `action: receive`·`send`로 적는다 | AAV-001 |
| 오퍼레이션의 `messages`가 `#/components/messages/…`를 가리킨다 | `#/channels/<채널>/messages/<키>` | AAV-002 |
| 서버 문서에서 클라이언트가 보내는 메시지를 `action: send`로 적는다 | 이 app이 받으므로 `receive` | (뜻이 뒤집힌다) |
| 접속하는 쪽의 문서에 `protocol: mybroker`처럼 지어낸 이름을 적는다 | 실제 protocol(`wss`)을 적고 `backend.controller`에서 `asyncapi`를 뺀다 | (검사되지 않는다) |
| 서버를 열면서 `backend.controller`에 `asyncapi`를 빠뜨린다 | `asyncapi`와 `backend.ws`를 선언한다 | FTAAV-001, YGV-034, MFV-080 |
| `servers`를 생략한다 | `protocol: ws`나 `wss`인 서버 하나를 적는다 | AAV-003 |
| `host: wss://a.example/ws` | `host: a.example`, 경로는 채널의 `address` | AAV-003 |
| `address: relay`, `/ws/{room}`, `/ws/` | `address: /ws`. 방 이름은 payload에 | AAV-007 |
| 오퍼레이션 이름 `receivePing`, `on-ping` | `Ping` | AAV-008 |
| 오퍼레이션 하나에 메시지 여럿 | 메시지마다 오퍼레이션 하나 | AAV-009 |
| `type: {type: string}`이나 `enum: [ping]`으로 메시지를 가른다 | `type: {const: ping}`, `required: [type]` | AAV-011 |
| `const`만 적고 `required`를 빼먹는다 | `required`에도 적는다 | AAV-011 |
| 거절 메시지에 `reason`, `error` 같은 속성을 둔다 | `status`, `code`, `message` | AAV-012 |
| `correlationId`를 요청에만 적는다 | 답에도 적는다 | AAV-013 |
| 토큰을 `headers`나 payload에 적는다 | 서버의 `security` | AAV-004 |
