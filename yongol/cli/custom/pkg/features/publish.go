//ff:type feature=features type=model
//ff:what Publish — op가 발행하는 메시지 하나(토픽과 메시지 필드 → 타입)
package features

// Publish is one message an op publishes to the queue when it succeeds:
// the topic and the message fields with their scalar types (MessageTypes).
// The op's TANGDOWN document publishes it with the queue Publish do; the
// subscribers of the topic are the Topic entries of the catalog.
type Publish struct {
	Topic   string            `yaml:"topic" json:"topic"`               // e.g. "workflow.executed"
	Message map[string]string `yaml:"message" json:"message,omitempty"` // field (snake_case) → type
}
