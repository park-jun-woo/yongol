package asyncapi

// baseDoc is a correct server document the tests break one edit at a time.
const baseDoc = `asyncapi: 3.1.0
info: {title: 중계, version: "1.0.0"}
servers:
  main:
    host: 127.0.0.1:8080
    protocol: ws
    security: [{$ref: '#/components/securitySchemes/user'}]
channels:
  relay:
    address: /ws
    x-yongol-error: rejected
    messages:
      join: {$ref: '#/components/messages/join'}
      joined: {$ref: '#/components/messages/joined'}
      leave: {$ref: '#/components/messages/leave'}
      news: {$ref: '#/components/messages/news'}
      rejected: {$ref: '#/components/messages/rejected'}
operations:
  Join:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/join'}]
    reply:
      channel: {$ref: '#/channels/relay'}
      messages: [{$ref: '#/channels/relay/messages/joined'}]
  Leave:
    action: receive
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/leave'}]
  News:
    action: send
    channel: {$ref: '#/channels/relay'}
    messages: [{$ref: '#/channels/relay/messages/news'}]
components:
  securitySchemes:
    user: {type: http, scheme: bearer}
  schemas:
    room: {type: string, minLength: 1}
    tree:
      type: object
      properties:
        children: {type: array, items: {$ref: '#/components/schemas/tree'}}
  messages:
    join:
      correlationId: {location: $message.payload#/id}
      payload:
        type: object
        required: [type, id, room]
        properties:
          type: {const: join}
          id: {type: string}
          room: {$ref: '#/components/schemas/room'}
          tree: {$ref: '#/components/schemas/tree'}
    joined:
      correlationId: {location: $message.payload#/re}
      payload:
        type: object
        required: [type, re]
        properties:
          type: {const: joined}
          re: {type: string}
    leave:
      payload:
        type: object
        required: [type]
        properties:
          type: {const: leave}
          joinedAt: {type: [string, "null"], format: date-time}
    news:
      payload:
        type: object
        properties:
          body: {type: string}
    rejected:
      correlationId: {location: $message.payload#/re}
      payload:
        type: object
        required: [type, status]
        properties:
          type: {const: rejected}
          status: {type: integer}
          code: {type: string}
          message: {type: string}
          re: {type: string}
`
