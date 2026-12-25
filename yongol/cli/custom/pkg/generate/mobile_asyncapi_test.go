//ff:type feature=generate type=test
//ff:what mobileAsyncAPI — 모바일 시험의 WSS 서버 계약(bearer): 서버가 받고 답하는 AskRoom, 답 없이 받는 LeaveRoom, 서버가 보내는 RoomNews
package generate

const mobileAsyncAPI = `asyncapi: 3.1.0
info: {title: phone, version: "1"}
defaultContentType: application/json
servers:
  main: {host: "gateway.example", protocol: wss, security: [{type: http, scheme: bearer}]}
channels:
  room:
    address: /live
    messages:
      askRoom: {payload: {type: object, required: [op], properties: {op: {const: ask}, text: {type: string}}}}
      roomAnswer: {payload: {type: object, required: [op], properties: {op: {const: answer}, text: {type: string}}}}
      leaveRoom: {payload: {type: object, required: [op], properties: {op: {const: leave}}}}
      roomNews: {payload: {type: object, required: [op], properties: {op: {const: news}, text: {type: string}}}}
operations:
  AskRoom:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/askRoom'}]
    reply: {channel: {$ref: '#/channels/room'}, messages: [{$ref: '#/channels/room/messages/roomAnswer'}]}
  LeaveRoom:
    action: receive
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/leaveRoom'}]
  RoomNews:
    action: send
    channel: {$ref: '#/channels/room'}
    messages: [{$ref: '#/channels/room/messages/roomNews'}]
`
