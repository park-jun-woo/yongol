//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what parse — 부분집합이 받지 않는 것 하나하나가 그 자리에서 정한 코드로만 거절된다
package asyncapi

import "testing"

func TestParseSubset(t *testing.T) {
	const (
		host   = "    host: 127.0.0.1:8080\n"
		addr   = "    address: /ws\n"
		act    = "    action: receive\n"
		leave  = "    leave:\n"
		comp   = "components:\n"
		scheme = "{type: http, scheme: bearer}"
		room   = "room: {type: string, minLength: 1}"
		ref    = "#/components/securitySchemes/user"
	)
	for _, tc := range []struct{ old, new, want string }{
		{"info:", "id: 'urn:a'\ninfo:", "2:1 AAV-004"},
		{"title: 중계", "title: 중계, license: {name: MIT}", "2:23 AAV-004"},
		{"info:", "defaultContentType: application/cbor\ninfo:", "2:21 AAV-004"},
		{"info:", "defaultContentType: application/json\nx-mine: {x-yongol: 1}\ninfo:", ""},
		{"info:", "x-yongol-error: rejected\ninfo:", "2:1 AAV-005"},
		{host, host + "    pathname: /a\n", "6:5 AAV-004"},
		{host, host + "    variables: {}\n", "6:5 AAV-004"},
		{host, host + "    bindings: {}\n", "6:5 AAV-004"},
		{host, host + "    protocolVersion: '13'\n", "6:5 AAV-004"},
		{host, host + "    description: a\n", "6:5 AAV-004"},
		{addr, addr + "    parameters: {}\n", "11:5 AAV-004"},
		{addr, addr + "    servers: []\n", "11:5 AAV-004"},
		{addr, addr + "    bindings: {}\n", "11:5 AAV-004"},
		{addr, addr + "    x-yongol-eror: news\n    x-note: 1\n", "11:5 AAV-005"},
		{addr, "    address: null\n", "10:14 AAV-007"},
		{addr, "", "9:3 AAV-007"},
		{addr, "    address: ws\n", "10:14 AAV-007"},
		{addr, "    address: /ws/{id}\n", "10:14 AAV-007"},
		{addr, "    address: /ws?a=1\n", "10:14 AAV-007"},
		{addr, "    address: /ws/\n", "10:14 AAV-007"},
		{addr, "    address: /a/../ws\n", "10:14 AAV-007"},
		{"operations:\n", "  other: {address: /ws}\noperations:\n", "18:20 AAV-007"},
		{"operations:\n", "  other: {address: /b}\noperations:\n", "18:3 AAV-009"},
		{"operations:\n", "  other: {$ref: '#/channels/relay'}\noperations:\n", "18:17 AAV-002"},
		{act, act + "    traits: []\n", "21:5 AAV-004"},
		{act, act + "    bindings: {}\n", "21:5 AAV-004"},
		{act, act + "    security: []\n", "21:5 AAV-004"},
		{leave, leave + "      headers: {type: object}\n", "63:7 AAV-004"},
		{leave, leave + "      traits: []\n", "63:7 AAV-004"},
		{leave, leave + "      bindings: {}\n", "63:7 AAV-004"},
		{leave, leave + "      examples: [{payload: {}}]\n", "63:7 AAV-004"},
		{leave, leave + "      contentType: text/plain\n", "63:20 AAV-004"},
		{leave, leave + "      contentType: application/json\n      name: a\n      title: b\n      summary: c\n      description: d\n", ""},
		{"          body: {type: string}\n", "          body: {type: string}\n    raw:\n      payload: {schemaFormat: 'application/vnd.aai.asyncapi;version=3.1.0', schema: {type: object}}\n", "75:17 AAV-004, 75:77 AAV-004"},
		{comp, comp + "  correlationIds: {}\n", "35:3 AAV-004"},
		{comp, comp + "  channels: {}\n", "35:3 AAV-004"},
		{"{location: $message.payload#/id}", "{location: $message.payload#/id, description: a}", "45:55 AAV-004"},
		{room, "room: {type: string, nullable: true}", "38:26 AAV-004"},
		{room, "room: {$id: 'http://a/b', type: string}", "38:12 AAV-004"},
		{room, "room: {properties: {nullable: {definitions: {}}}}", "38:36 AAV-004"},
		{room, "room: {allOf: [{x-yongol-a: 1}], not: {discriminator: a}}", "38:21 AAV-005, 38:44 AAV-004"},
		{room, "room: {const: {nullable: 1}, default: {$ref: a}}", ""},
		{room, "room: {$ref: './room.yaml'}", "38:18 AAV-002"},
		{room, "room: {$ref: '#/components/schemas/none'}", "38:18 AAV-002"},
		{room, "room: {$ref: '#/components/schemas/tree/properties/children'}", "38:18 AAV-002"},
		{room, "room: {$ref: '#/components/schemas/tree', maxLength: 3}", "38:47 AAV-002"},
		{room, "room: {$ref: '#/components/schemas/room'}", "38:5 AAV-002"},
		{room, "room: {allOf: [{not: {$ref: '#/components/schemas/room'}}]}", "38:5 AAV-002"},
		{room, "room: {$ref: '#/components/schemas/lot'}\n    lot: {anyOf: [{$ref: '#/components/schemas/lot'}]}", "39:5 AAV-002"},
		{scheme, "{type: httpApiKey, name: X-API-Key, in: header, description: a}", ""},
		{scheme, "{type: httpApiKey, name: a, in: query}", "36:43 AAV-006"},
		{scheme, "{type: httpApiKey, name: a, in: cookie}", "36:43 AAV-006"},
		{scheme, "{type: httpApiKey, name: authorization, in: header}", "36:36 AAV-006"},
		{scheme, "{type: httpApiKey, name: 'a b', in: header}", "36:36 AAV-006"},
		{scheme, "{type: httpApiKey, name: a, in: header, x-yongol-a: 1}", "36:51 AAV-005"},
		{scheme, "{type: http, scheme: basic}", "36:32 AAV-006"},
		{scheme, "{type: http, scheme: bearer, bearerFormat: opaque}", "36:54 AAV-006"},
		{scheme, "{type: http, scheme: bearer, bearerFormat: JWT, description: a}", ""},
		{scheme, "{type: userPassword}", "36:18 AAV-006"},
		{scheme, "{type: X509}", ""},
		{scheme, "{$ref: '#/components/securitySchemes/b'}\n    b: {type: X509}", "36:18 AAV-002"},
		{"{$ref: '" + ref + "'}", "{type: X509}", ""},
		{"{$ref: '" + ref + "'}", "{type: symmetricEncryption}", "7:23 AAV-006"},
		{"{$ref: '" + ref + "'}", "{$ref: '#/components/schemas/room'}", "7:23 AAV-002"},
		{"{$ref: '" + ref + "'}", "{$ref: '" + ref + "', a: 1}", "7:60 AAV-002"},
		{"    host: 127.0.0.1:8080\n", "    host: 'ws://a/b'\n", "5:11 AAV-003"},
		{"    host: 127.0.0.1:8080\n", "    host: 'a:{port}'\n", "5:11 AAV-003"},
		{"  main:\n" + host + "    protocol: ws\n    security: [{$ref: '" + ref + "'}]\n", "  main: {$ref: '#/x-main'}\nx-main: {host: a, protocol: ws}\n", "4:16 AAV-002"},
		{"protocol: ws\n", "protocol: WS\n", "6:15 AAV-003"},
		{"channels:\n", "  b: {host: b, protocol: wss}\nchannels:\n", "8:3 AAV-003"},
		{"channels:\n", "  b: {host: b, protocol: amqp}\nchannels:\n", "8:26 AAV-003"},
		{"channels:\n", "  b: {$ref: '#/servers/none'}\nchannels:\n", "8:13 AAV-002"},
		{"channels:\n", "  b: {$ref: '#/servers/b'}\nchannels:\n", "8:13 AAV-002"},
	} {
		_, ds := parse("a.yaml", []byte(edited(t, tc.old, tc.new)))
		if got := diagLines(ds); got != tc.want {
			t.Errorf("%s\n got %s, want %s (%v)", tc.new, got, tc.want, ds)
		}
	}
}
